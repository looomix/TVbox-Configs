// TVBox 订阅生成器：抓取 sources.json 中的上游源链接，解析合并去重后
// 并发探测每个 CMS 接口，只把真正可用的源写入 api/tvbox.json。
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	sourcesFile = "sources.json"
	outputFile  = "api/tvbox.json"
	workers     = 32
	maxSites    = 80
	probeTime   = 8 * time.Second
	feedTime    = 25 * time.Second
	totalTime   = 100 * time.Second
	maxFeed     = 6 << 20
	maxBody     = 2 << 20
)

var allowedGroups = map[string]bool{
	"综合": true, "影视": true, "动漫": true, "综艺": true, "短剧": true,
	"少儿": true, "体育": true, "资讯": true, "纪录片": true, "4K": true, "其他": true,
}

var flags = []string{"youku", "qq", "iqiyi", "qiyi", "letv", "sohu", "tudou", "pptv", "mgtv", "wasu", "bilibili"}

var restrictedWords = []string{
	"成人", "18+", "🔞", "nsfw", "porn", "【黄】", "黄片", "色情", "情色",
	"黑料", "白嫖", "麻豆", "番号", "无码", "女优", "里番", "杏吧", "色a-v",
	"老色", "色逼", "jkun", "slapibf", "mdzyapi", "ddapi", "jingpinx", "kxgav",
	"aosikazy", "bhziyuan", "155api", "vnzyz", "pgxdy", "xingba", "apilsbzy",
	"danaizi", "zuidapi", "thzy1", "heiliao", "apiyutu", "玉兔", "美少女", "msnii",
}

// traditionalReplacer 将站名中常见的繁体字统一为简体。
var traditionalReplacer = strings.NewReplacer(
	"風", "风", "紅", "红", "資", "资", "視", "视", "鷹", "鹰", "盡", "尽",
	"無", "无", "點", "点", "採", "采", "鏡", "镜", "網", "网", "動", "动",
	"愛", "爱", "樂", "乐", "電", "电", "龍", "龙", "極", "极", "質", "质",
	"優", "优", "庫", "库", "線", "线", "劇", "剧", "場", "场", "飛", "飞",
)

// nameAliases 用于修正无法靠统一规则归并的特殊站名，键为清洗后的小写名称。
var nameAliases = map[string]string{
	"优质库1080": "优质资源",
	"暴風":      "暴风资源",
	"艾旦":      "爱蛋资源",
}

type feed struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type source struct {
	Name  string `json:"name"`
	API   string `json:"api"`
	Group string `json:"group"`
}

type live struct {
	Name  string `json:"name"`
	URL   string `json:"url"`
	Group string `json:"group"`
}

type sourceConfig struct {
	Feeds []feed   `json:"feeds"`
	Extra []source `json:"extra"`
	Lives []live   `json:"lives"`
}

type site struct {
	Key         string `json:"key"`
	Name        string `json:"name"`
	Type        int    `json:"type"`
	API         string `json:"api"`
	Searchable  int    `json:"searchable"`
	QuickSearch int    `json:"quickSearch"`
	Filterable  int    `json:"filterable"`
	Ext         string `json:"ext"`
	Group       string `json:"group"`
}

type liveOut struct {
	Group string `json:"group"`
	Name  string `json:"name"`
	Type  int    `json:"type"`
	URL   string `json:"url"`
}

type tvboxConfig struct {
	Spider  string    `json:"spider"`
	Sites   []site    `json:"sites"`
	Lives   []liveOut `json:"lives"`
	Parses  []any     `json:"parses"`
	Flags   []string  `json:"flags"`
	Version string    `json:"version"`
}

type result struct {
	source  source
	latency int
}

var (
	feedClient = &http.Client{Timeout: 12 * time.Second}
	probeHTTP  = &http.Client{
		Timeout: probeTime,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("too many redirects")
			}
			return nil
		},
	}
)

func main() {
	cfg, err := loadSources(sourcesFile)
	if err != nil {
		log.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()

	fetched := fetchAll(ctx, cfg.Feeds)
	all := append(fetched, cfg.Extra...)
	candidates := prepare(all)
	if len(candidates) == 0 {
		log.Fatal("没有找到可探测的源")
	}

	results := probeAll(candidates)
	if len(results) == 0 {
		log.Fatal("没有探测到可用源，保留原有 api/tvbox.json 不变")
	}
	sort.Slice(results, func(i, j int) bool {
		if results[i].latency != results[j].latency {
			return results[i].latency < results[j].latency
		}
		return results[i].source.Name < results[j].source.Name
	})
	if len(results) > maxSites {
		results = results[:maxSites]
	}

	out := buildConfig(results, cfg.Lives)
	changed, err := writeJSON(outputFile, out)
	if err != nil {
		log.Fatal(err)
	}
	if changed {
		fmt.Printf("已生成 %s：%d 个可用源（候选 %d 个）\n", outputFile, len(out.Sites), len(candidates))
	} else {
		fmt.Printf("%s 无变化：%d 个可用源（候选 %d 个）\n", outputFile, len(out.Sites), len(candidates))
	}
}

func loadSources(path string) (*sourceConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg sourceConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("解析 %s 失败: %w", path, err)
	}
	return &cfg, nil
}

// fetchAll 并发抓取全部上游链接并解析出源列表。
func fetchAll(ctx context.Context, feeds []feed) []source {
	var (
		wg sync.WaitGroup
		mu sync.Mutex
		ok []source
	)
	for _, f := range feeds {
		wg.Add(1)
		go func(f feed) {
			defer wg.Done()
			items, err := fetchFeed(ctx, f)
			if err != nil {
				log.Printf("抓取 %s 失败: %v", f.Name, err)
				return
			}
			log.Printf("抓取 %s：解析到 %d 个源", f.Name, len(items))
			mu.Lock()
			ok = append(ok, items...)
			mu.Unlock()
		}(f)
	}
	wg.Wait()
	return ok
}

func fetchFeed(parent context.Context, f feed) ([]source, error) {
	ctx, cancel := context.WithTimeout(parent, feedTime)
	defer cancel()
	var lastErr error
	for _, candidate := range feedCandidates(f.URL) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, candidate, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; TVBoxConfigs/1.0)")
		resp, err := feedClient.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxFeed+1))
		resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK || len(body) > maxFeed {
			lastErr = fmt.Errorf("HTTP %d: %v", resp.StatusCode, readErr)
			continue
		}
		items := parseFeed(body)
		if len(items) > 0 {
			return items, nil
		}
		lastErr = errors.New("解析结果为空")
	}
	if lastErr == nil {
		lastErr = errors.New("无可用抓取地址")
	}
	return nil, lastErr
}

// feedCandidates 返回原始地址及 GitHub raw 的镜像回退地址。
func feedCandidates(raw string) []string {
	raw = strings.TrimSpace(raw)
	out := []string{raw}
	norm := strings.Replace(raw, "https://github.com/", "https://raw.githubusercontent.com/", 1)
	norm = strings.Replace(norm, "/blob/", "/", 1)
	norm = strings.Replace(norm, "/refs/heads/", "/", 1)
	if norm != raw && norm != "" {
		out = append(out, norm)
	}
	const prefix = "https://raw.githubusercontent.com/"
	if strings.HasPrefix(norm, prefix) {
		parts := strings.SplitN(strings.TrimPrefix(norm, prefix), "/", 4)
		if len(parts) == 4 {
			out = append(out, fmt.Sprintf("https://cdn.jsdelivr.net/gh/%s/%s@%s/%s", parts[0], parts[1], parts[2], parts[3]))
		}
		out = append(out, "https://gh-proxy.com/"+norm)
	}
	seen := map[string]bool{}
	uniq := out[:0]
	for _, u := range out {
		if u != "" && !seen[u] {
			seen[u] = true
			uniq = append(uniq, u)
		}
	}
	return uniq
}

func parseFeed(data []byte) []source {
	data = bytes.TrimSpace(bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF}))
	if len(data) == 0 {
		return nil
	}
	if data[0] == '{' || data[0] == '[' {
		if items, ok := parseJSON(data); ok {
			return items
		}
	}
	if decoded, ok := decodeBase64(string(data)); ok && (bytes.HasPrefix(bytes.TrimSpace(decoded), []byte("{")) || bytes.HasPrefix(bytes.TrimSpace(decoded), []byte("["))) {
		return parseFeed(decoded)
	}
	return parseLines(string(data))
}

func decodeBase64(text string) ([]byte, bool) {
	text = strings.TrimSpace(text)
	if len(text) < 16 {
		return nil, false
	}
	for _, enc := range []*base64.Encoding{base64.StdEncoding, base64.RawStdEncoding, base64.URLEncoding, base64.RawURLEncoding} {
		if out, err := enc.DecodeString(text); err == nil && len(out) > 0 {
			return out, true
		}
	}
	return nil, false
}

func parseJSON(data []byte) ([]source, bool) {
	var root any
	if err := json.Unmarshal(data, &root); err != nil {
		if err := json.Unmarshal(repairJSON(data), &root); err != nil {
			return nil, false
		}
	}
	items := sourcesFromAny(root)
	return items, len(items) > 0
}

func sourcesFromAny(v any) []source {
	switch node := v.(type) {
	case []any:
		var out []source
		for _, elem := range node {
			switch e := elem.(type) {
			case map[string]any:
				if s, ok := itemSource(e, ""); ok {
					out = append(out, s)
				}
			case string:
				out = append(out, parseLines(e)...)
			}
		}
		return out
	case map[string]any:
		for _, key := range []string{"api_site", "apiSite", "sites_map"} {
			if m, ok := node[key].(map[string]any); ok {
				keys := make([]string, 0, len(m))
				for k := range m {
					keys = append(keys, k)
				}
				sort.Strings(keys)
				var out []source
				for _, k := range keys {
					switch entry := m[k].(type) {
					case map[string]any:
						if s, ok := itemSource(entry, k); ok {
							out = append(out, s)
						}
					case string:
						if usableURL(entry) {
							out = append(out, source{Name: k, API: entry})
						}
					}
				}
				return out
			}
		}
		for _, key := range []string{"sites", "sources", "list", "data", "api_sites"} {
			if arr, ok := node[key].([]any); ok {
				return sourcesFromAny(arr)
			}
		}
	}
	return nil
}

// itemSource 将上游 JSON 中的一个站点条目转换为源；过滤插件源和受限内容。
func itemSource(m map[string]any, fallbackName string) (source, bool) {
	if truthy(m["disabled"]) || (m["enabled"] != nil && !truthy(m["enabled"])) {
		return source{}, false
	}
	if t := fmt.Sprint(m["type"]); t == "3" || t == "4" {
		return source{}, false
	}
	api := firstString(m, "api", "url", "baseUrl", "base_url")
	if !usableURL(api) {
		return source{}, false
	}
	lowerAPI := strings.ToLower(api)
	if strings.HasPrefix(lowerAPI, "csp_") || strings.Contains(lowerAPI, ".jar") ||
		strings.HasSuffix(lowerAPI, ".js") || strings.HasSuffix(lowerAPI, ".py") {
		return source{}, false
	}
	name := firstString(m, "name", "title", "key")
	if name == "" {
		name = fallbackName
	}
	group := firstString(m, "group", "category")
	if truthy(m["isAdult"]) || truthy(m["adult"]) || truthy(m["nsfw"]) || isRestricted(name, group, api) {
		return source{}, false
	}
	return source{Name: name, API: api, Group: group}, true
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := m[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

func truthy(v any) bool {
	switch x := v.(type) {
	case bool:
		return x
	case float64:
		return x != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(x))
		return s == "true" || s == "1" || s == "yes" || s == "on"
	}
	return false
}

func parseLines(text string) []source {
	var out []source
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		cols := strings.Split(line, "|")
		if len(cols) == 1 {
			cols = strings.SplitN(line, ",", 2)
		}
		name, api := "", strings.TrimSpace(cols[0])
		if len(cols) >= 2 {
			name = strings.TrimSpace(cols[0])
			api = strings.TrimSpace(cols[1])
		}
		api = strings.TrimRight(api, "/")
		if !usableURL(api) || isRestricted(name, "", api) {
			continue
		}
		out = append(out, source{Name: name, API: api})
	}
	return out
}

// repairJSON 去掉上游配置里常见的注释与尾随逗号（跳过字符串内部）。
func repairJSON(data []byte) []byte {
	s := strings.TrimPrefix(string(data), "\ufeff")
	var b strings.Builder
	b.Grow(len(s))
	inStr, escaped := false, false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if inStr {
			b.WriteByte(c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			b.WriteByte(c)
		} else if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
		} else if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
		} else {
			b.WriteByte(c)
		}
	}
	out := b.String()
	cleaned := make([]byte, 0, len(out))
	inStr, escaped = false, false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inStr {
			cleaned = append(cleaned, c)
			if escaped {
				escaped = false
			} else if c == '\\' {
				escaped = true
			} else if c == '"' {
				inStr = false
			}
			continue
		}
		if c == '"' {
			inStr = true
			cleaned = append(cleaned, c)
		} else if c == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\t' || out[j] == '\r' || out[j] == '\n') {
				j++
			}
			if j == len(out) || (out[j] != '}' && out[j] != ']') {
				cleaned = append(cleaned, c)
			}
		} else {
			cleaned = append(cleaned, c)
		}
	}
	return cleaned
}

// prepare 清洗接口地址、排除受限分组并按域名+路径去重。
func prepare(list []source) []source {
	out := make([]source, 0, len(list))
	seen := make(map[string]int, len(list))
	for _, s := range list {
		if isRestricted(s.Name, s.Group, s.API) {
			continue
		}
		s.Name = cleanName(s.Name)
		s.Group = normalizeGroup(s.Group)
		if s.Group == "" || isRestricted(s.Name, s.Group, s.API) {
			continue
		}
		api, host, ok := normalizeAPI(s.API)
		if !ok {
			continue
		}
		if s.Name == "" {
			s.Name = host
		}
		key := strings.ToLower(host) + apiPath(api)
		if idx, exists := seen[key]; exists {
			if strings.HasPrefix(api, "https://") && strings.HasPrefix(out[idx].API, "http://") {
				out[idx] = source{Name: s.Name, API: api, Group: s.Group}
			}
			continue
		}
		seen[key] = len(out)
		out = append(out, source{Name: s.Name, API: api, Group: s.Group})
	}
	return out
}

func normalizeAPI(raw string) (api, host string, ok bool) {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		return "", "", false
	}
	path := strings.TrimRight(u.Path, "/")
	if path == "" || strings.Contains(strings.ToLower(path), "/at/xml") {
		return "", "", false
	}
	u.RawQuery, u.Fragment = "", ""
	u.Path, u.RawPath = path, ""
	host = strings.ToLower(u.Hostname())
	return u.String(), host, true
}

func apiPath(api string) string {
	u, err := url.Parse(api)
	if err != nil {
		return api
	}
	return strings.ToLower(strings.TrimRight(u.Path, "/"))
}

func usableURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if host == "localhost" {
		return false
	}
	if ip := net.ParseIP(host); ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsUnspecified() || ip.IsLinkLocalUnicast()) {
		return false
	}
	return true
}

func cleanName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	name = strings.Trim(name, " -_|")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '|' || r == ',' {
			return ' '
		}
		return r
	}, name)
}

// canonicalName 将上游杂乱站名清洗为统一的“<品牌>资源”，并提取原有线路编号。
func canonicalName(raw, api string) (string, int) {
	s := stripBrackets(raw)
	var b strings.Builder
	space := false
	for _, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			space = false
			b.WriteRune(r)
		} else if unicode.IsSpace(r) {
			space = true
		}
	}
	tokens := strings.Fields(b.String())
	if len(tokens) > 1 && tokens[0] == "影视" {
		tokens = tokens[1:]
	}
	joined := strings.Join(tokens, "")
	joined = traditionalReplacer.Replace(joined)
	for _, suffix := range []string{"zyk", "api"} {
		joined = trimSuffixFold(joined, suffix)
	}
	if joined == "" {
		joined = fallbackBrand(api)
	}
	if alias, ok := nameAliases[strings.ToLower(joined)]; ok {
		return alias, 0
	}
	base, variant := splitVariant(joined)
	return canonicalBase(base), variant
}

func canonicalBase(s string) string {
	if i := strings.Index(s, "资源"); i >= 0 {
		s = s[:i]
	}
	for {
		trimmed := false
		for _, suffix := range []string{"采集", "点播", "影视", "影集", "动漫", "镜像", "站", "网"} {
			if strings.HasSuffix(s, suffix) && len(s) > len(suffix) {
				s = strings.TrimSuffix(s, suffix)
				trimmed = true
				break
			}
		}
		if !trimmed {
			break
		}
	}
	s = trimLatinTag(s)
	if alias, ok := nameAliases[strings.ToLower(s)]; ok {
		return alias
	}
	if s == "" {
		s = "未知"
	}
	return s + "资源"
}

func stripBrackets(s string) string {
	pairs := map[rune]rune{'[': ']', '【': '】', '(': ')', '（': '）', '{': '}', '［': '］'}
	var closing rune
	var b strings.Builder
	for _, r := range s {
		if closing != 0 {
			if r == closing {
				closing = 0
			}
			continue
		}
		if c, ok := pairs[r]; ok {
			closing = c
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func trimSuffixFold(s, suffix string) string {
	if len(s) > len(suffix) && strings.EqualFold(s[len(s)-len(suffix):], suffix) {
		return s[:len(s)-len(suffix)]
	}
	return s
}

func splitVariant(s string) (string, int) {
	for i, suffix := range []string{"一号", "二号", "三号", "四号", "五号", "六号", "七号", "八号", "九号"} {
		if strings.HasSuffix(s, suffix) && len(s) > len(suffix) {
			return strings.TrimSuffix(s, suffix), i + 1
		}
	}
	end := len(s)
	for end > 0 && s[end-1] >= '0' && s[end-1] <= '9' {
		end--
	}
	if end == len(s) || end == 0 {
		return s, 0
	}
	n, err := strconv.Atoi(s[end:])
	if err != nil || n <= 0 || n > 99 {
		return s, 0
	}
	return s[:end], n
}

// trimLatinTag 去掉中文品牌后附带的纯英文线路标签，如“无尽CC”“无尽NET”。
func trimLatinTag(s string) string {
	i := len(s)
	for i > 0 && ((s[i-1] >= 'a' && s[i-1] <= 'z') || (s[i-1] >= 'A' && s[i-1] <= 'Z')) {
		i--
	}
	if len(s)-i < 2 || i == 0 {
		return s
	}
	for _, r := range s[:i] {
		if unicode.Is(unicode.Han, r) {
			return s[:i]
		}
	}
	return s
}

func fallbackBrand(api string) string {
	host := hostLabel(api)
	parts := strings.Split(host, ".")
	if len(parts) >= 2 {
		host = parts[len(parts)-2]
	}
	host = strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, host)
	if host == "" {
		return "未知"
	}
	return host
}

func normalizeGroup(group string) string {
	group = strings.TrimSpace(group)
	if group == "成人" || group == "18+" || group == "18+ 成人" {
		return ""
	}
	if allowedGroups[group] {
		return group
	}
	return "综合"
}

func isRestricted(name, group, api string) bool {
	text := strings.ToLower(name + " " + group + " " + api)
	for _, word := range restrictedWords {
		if strings.Contains(text, word) {
			return true
		}
	}
	return false
}

func probeAll(sources []source) []result {
	ctx, cancel := context.WithTimeout(context.Background(), totalTime)
	defer cancel()

	jobs := make(chan source)
	results := make(chan result, len(sources))
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for s := range jobs {
				if ms, ok := probe(ctx, s.API); ok {
					results <- result{source: s, latency: ms}
				}
			}
		}()
	}
	for _, s := range sources {
		jobs <- s
	}
	close(jobs)
	wg.Wait()
	close(results)

	out := make([]result, 0, len(sources))
	for r := range results {
		out = append(out, r)
	}
	return out
}

func probe(ctx context.Context, api string) (int, bool) {
	u := api + "?ac=videolist&pg=1"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, false
	}
	req.Header.Set("User-Agent", "okhttp/3.15")
	req.Header.Set("Accept", "application/json,text/plain,*/*")

	start := time.Now()
	resp, err := probeHTTP.Do(req)
	if err != nil {
		return 0, false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, false
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return 0, false
	}
	body = bytes.TrimSpace(bytes.TrimPrefix(body, []byte{0xEF, 0xBB, 0xBF}))

	var data struct {
		List []map[string]any `json:"list"`
	}
	if json.Unmarshal(body, &data) != nil || len(data.List) == 0 {
		return 0, false
	}
	first := data.List[0]
	_, hasID := first["vod_id"]
	_, hasName := first["vod_name"]
	if !hasID && !hasName {
		return 0, false
	}
	return int(time.Since(start).Milliseconds()), true
}

func buildConfig(results []result, lives []live) *tvboxConfig {
	usedNames := make(map[string]bool, len(results))
	usedKeys := make(map[string]bool, len(results))
	sites := make([]site, 0, len(results))
	for _, r := range results {
		base, variant := canonicalName(r.source.Name, r.source.API)
		name := base
		if variant > 0 {
			name = fmt.Sprintf("%s%d", base, variant)
		}
		if usedNames[name] {
			for n := 2; ; n++ {
				candidate := fmt.Sprintf("%s%d", base, n)
				if !usedNames[candidate] {
					name = candidate
					break
				}
			}
		}
		usedNames[name] = true

		sites = append(sites, site{
			Key:         makeKey(r.source.API, usedKeys),
			Name:        name,
			Type:        1,
			API:         r.source.API,
			Searchable:  1,
			QuickSearch: 1,
			Filterable:  1,
			Ext:         "",
			Group:       r.source.Group,
		})
	}

	out := &tvboxConfig{
		Spider:  "",
		Sites:   sites,
		Lives:   make([]liveOut, 0, len(lives)),
		Parses:  []any{},
		Flags:   append([]string(nil), flags...),
		Version: "1.0",
	}
	for _, l := range lives {
		u := strings.TrimSpace(l.URL)
		if u == "" {
			continue
		}
		group := cleanName(l.Group)
		if group == "" {
			group = "live"
		}
		name := cleanName(l.Name)
		if name == "" {
			name = group
		}
		kind := 0
		lower := strings.ToLower(strings.SplitN(u, "?", 2)[0])
		if strings.HasSuffix(lower, ".m3u") || strings.HasSuffix(lower, ".m3u8") {
			kind = 1
		}
		out.Lives = append(out.Lives, liveOut{Group: group, Name: name, Type: kind, URL: u})
	}
	return out
}

func hostLabel(api string) string {
	u, err := url.Parse(api)
	if err != nil {
		return "source"
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

func makeKey(api string, used map[string]bool) string {
	var b strings.Builder
	for _, r := range strings.ToLower(hostLabel(api)) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
		if b.Len() >= 18 {
			break
		}
	}
	base := strings.Trim(b.String(), "-")
	if base == "" {
		base = "cms"
	}
	base = fmt.Sprintf("%s-%04x", base, crc32.ChecksumIEEE([]byte(api))%0x10000)
	key := base
	for i := 2; used[key]; i++ {
		key = fmt.Sprintf("%s%d", base, i)
	}
	used[key] = true
	return key
}

func writeJSON(path string, v any) (bool, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return false, err
	}
	data = append(data, '\n')
	if old, err := os.ReadFile(path); err == nil && bytes.Equal(old, data) {
		return false, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return false, err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return false, err
	}
	if err := os.Rename(tmp, path); err != nil {
		return false, err
	}
	return true, nil
}
