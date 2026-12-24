// TVBox 订阅生成器：读取 sources.json，并发探测每个 CMS 接口，
// 只把真正可用的源写入 api/tvbox.json，供 TVBox / 影视仓等客户端订阅。
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	sourcesFile = "sources.json"
	outputFile  = "api/tvbox.json"
	workers     = 24
	probeTime   = 10 * time.Second
	totalTime   = 75 * time.Second
	maxBody     = 2 << 20
)

var allowedGroups = map[string]bool{
	"综合": true, "影视": true, "动漫": true, "综艺": true, "短剧": true,
	"少儿": true, "体育": true, "资讯": true, "纪录片": true, "4K": true, "其他": true,
}

var flags = []string{"youku", "qq", "iqiyi", "qiyi", "letv", "sohu", "tudou", "pptv", "mgtv", "wasu", "bilibili"}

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
	Lives   []live   `json:"lives"`
	Sources []source `json:"sources"`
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
	UA    string `json:"ua,omitempty"`
	EPG   string `json:"epg,omitempty"`
	Logo  string `json:"logo,omitempty"`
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

var client = &http.Client{
	Timeout: probeTime,
	CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 {
			return errors.New("too many redirects")
		}
		return nil
	},
}

func main() {
	cfg, err := loadSources(sourcesFile)
	if err != nil {
		log.Fatal(err)
	}

	candidates := prepare(cfg.Sources)
	if len(candidates) == 0 {
		log.Fatal("sources.json 中没有可探测的源")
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

	out := buildConfig(results, cfg.Lives)
	changed, err := writeJSON(outputFile, out)
	if err != nil {
		log.Fatal(err)
	}
	if changed {
		fmt.Printf("已生成 %s：%d/%d 个源可用\n", outputFile, len(out.Sites), len(candidates))
	} else {
		fmt.Printf("%s 无变化：%d/%d 个源可用\n", outputFile, len(out.Sites), len(candidates))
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

// prepare 清洗接口地址、排除受限分组并按域名+路径去重。
func prepare(list []source) []source {
	out := make([]source, 0, len(list))
	seen := make(map[string]int, len(list))
	for _, s := range list {
		s.Name = cleanName(s.Name)
		s.Group = normalizeGroup(s.Group)
		if s.Group == "" || isRestricted(s.Name, s.API) {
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

func cleanName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == '|' || r == ',' {
			return ' '
		}
		return r
	}, name)
}

func normalizeGroup(group string) string {
	group = strings.TrimSpace(group)
	if group == "" {
		return "综合"
	}
	if group == "成人" || group == "18+" {
		return ""
	}
	if !allowedGroups[group] {
		return "综合"
	}
	return group
}

func isRestricted(name, api string) bool {
	text := strings.ToLower(name + " " + api)
	for _, word := range []string{"成人", "18+", "🔞", "nsfw", "porn"} {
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
	resp, err := client.Do(req)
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
	nameCount := make(map[string]int, len(results))
	for _, r := range results {
		nameCount[r.source.Name]++
	}

	usedNames := make(map[string]bool, len(results))
	usedKeys := make(map[string]bool, len(results))
	sites := make([]site, 0, len(results))
	for _, r := range results {
		name := r.source.Name
		if nameCount[name] > 1 {
			name = fmt.Sprintf("%s (%s)", name, hostLabel(r.source.API))
		}
		for n := 2; usedNames[name]; n++ {
			name = fmt.Sprintf("%s (%s %d)", r.source.Name, hostLabel(r.source.API), n)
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
