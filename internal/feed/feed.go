// Package feed fetches and parses remote video source lists. It understands the
// shapes commonly used by tvbox style projects: plain `名称|API` lines, flat
// json arrays ({name,url|api}), api_site objects ({api_site:{key:{name,api}}})
// and Base64-wrapped versions of any of those.
package feed

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/looomix/tvbox-configs/internal/model"
	"github.com/looomix/tvbox-configs/internal/safehttp"
)

const ua = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"

var stripSuffix = []string{"影视资源站", "资源站", "采集站", "接口站", "资源", "影视站"}

// defaultGroupConfig mirrors sources/groups.json. It is used when the file is
// absent and by unit tests. Adult markers are always checked before rules.
var defaultGroupConfig = model.GroupConfig{
	Version: 1,
	Groups:  []string{"综合", "影视", "动漫", "综艺", "短剧", "18+", "成人", "少儿", "体育", "资讯", "纪录片", "4K", "其他"},
	Rules: []model.GroupRule{
		{Group: "成人", Keywords: []string{"🔞", "nsfw", "成人", "番号", "麻豆", "杏吧", "黑料", "老色", "色猫", "aivin", "kxgav", "souav", "18av", "av网", "porn", "肉视频", "黄果", "黄豆", "成人短剧", "情色", "色情", "黄av", "jav", "大奶", "抖阴", "性爱", "湿妹", "水机", "香奶", "美少女", "白嫖", "花椒", "松视", "【黄】"}, Categories: []string{"nsfw", "adult", "porn", "18+av"}},
		{Group: "18+", Keywords: []string{"18+", "18禁", "r18", "r-18", "福利", "写真", "伦理", "深夜", "午夜", "擦边", "微密", "热舞"}, Categories: []string{"r18", "18+"}},
		{Group: "动漫", Keywords: []string{"动漫", "动画", "番剧", "二次元"}, Categories: []string{"anime", "动漫"}},
		{Group: "综艺", Keywords: []string{"综艺", "真人秀"}, Categories: []string{"variety", "综艺"}},
		{Group: "短剧", Keywords: []string{"短剧", "微短剧"}, Categories: []string{"short", "短剧"}},
		{Group: "少儿", Keywords: []string{"少儿", "儿童", "儿歌"}, Categories: []string{"kids", "少儿"}},
		{Group: "体育", Keywords: []string{"体育", "足球", "篮球"}, Categories: []string{"sports", "体育"}},
		{Group: "资讯", Keywords: []string{"新闻", "资讯"}, Categories: []string{"news", "资讯"}},
		{Group: "纪录片", Keywords: []string{"纪录片", "纪实", "探索"}, Categories: []string{"documentary", "纪录片"}},
		{Group: "4K", Keywords: []string{"4k", "蓝光", "超清"}, Categories: []string{"4k", "uhd"}},
	},
}

var (
	groupRulesMu sync.RWMutex
	groupRules   = defaultGroupConfig.Rules
)

// SetGroupConfig installs the rule table loaded from sources/groups.json.
func SetGroupConfig(cfg model.GroupConfig) {
	if len(cfg.Rules) == 0 {
		return
	}
	groupRulesMu.Lock()
	groupRules = append([]model.GroupRule(nil), cfg.Rules...)
	groupRulesMu.Unlock()
}

// normalizeFeedURL accepts the GitHub web URLs people actually paste and
// returns the raw file endpoint. A blob page parses as HTML (zero sources),
// which would leave the one-shot feed in the queue forever.
func normalizeFeedURL(raw string) string {
	raw = strings.TrimSpace(raw)
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return raw
	}
	if !strings.EqualFold(strings.TrimPrefix(u.Host, "www."), "github.com") {
		return raw
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segs) < 5 {
		return raw
	}
	mode := strings.ToLower(segs[2])
	if mode != "blob" && mode != "raw" {
		return raw
	}
	path := strings.Join(segs[4:], "/")
	if path == "" {
		return raw
	}
	branch := u.Query().Get("ref")
	if branch == "" {
		branch = segs[3]
	}
	return "https://raw.githubusercontent.com/" + segs[0] + "/" + segs[1] + "/" + branch + "/" + path
}

// feedCandidates returns the direct URL followed by GitHub mirror fallbacks
// for raw.githubusercontent.com URLs.
func feedCandidates(raw string) []string {
	raw = normalizeFeedURL(raw)
	out := []string{raw}
	u, err := url.Parse(raw)
	if err != nil {
		return out
	}
	if !strings.EqualFold(u.Host, "raw.githubusercontent.com") {
		return out
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(segs) < 4 {
		return out
	}
	owner, repo := segs[0], segs[1]
	rest := segs[2:]
	// raw.githubusercontent.com accepts refs/heads/<branch>/<path> in addition
	// to the short <branch>/<path> form; normalize before building jsDelivr.
	if len(rest) >= 4 && rest[0] == "refs" && (rest[1] == "heads" || rest[1] == "tags") {
		rest = rest[2:]
	}
	if len(rest) < 2 {
		return out
	}
	branch := rest[0]
	path := strings.Join(rest[1:], "/")
	if owner != "" && repo != "" && branch != "" && path != "" {
		out = append(out, "https://gh-proxy.com/"+raw)
		out = append(out, fmt.Sprintf("https://gcore.jsdelivr.net/gh/%s/%s@%s/%s", owner, repo, branch, path))
	}
	return out
}

// Fetch downloads one remote list (text or json) and returns its sources.
// GitHub raw feeds fall back to gh-proxy and jsDelivr when the direct request
// fails, and the body is capped at 4 MiB. Every request is SSRF-guarded.
func Fetch(rawURL string, timeout time.Duration) ([]model.Source, error) {
	if timeout <= 0 {
		timeout = 40 * time.Second
	}
	candidates := feedCandidates(rawURL)
	deadline := time.Now().Add(timeout)
	// #nosec G402 -- a public source list carries no secret. Refusing an
	// otherwise readable list only because its certificate expired would drop
	// every source behind it.
	client := safehttp.NewClient(0, true, false)

	var lastErr error
	for ci, candidate := range candidates {
		if !usableURL(candidate) {
			lastErr = fmt.Errorf("invalid feed url %q", candidate)
			continue
		}
		if err := safehttp.ValidateURL(candidate, false); err != nil {
			lastErr = err
			continue
		}
		for attempt := 0; attempt < 2; attempt++ {
			left := time.Until(deadline)
			if left <= 0 {
				lastErr = context.DeadlineExceeded
				break
			}
			if attempt > 0 {
				if left <= 600*time.Millisecond {
					break
				}
				time.Sleep(500 * time.Millisecond)
				left = time.Until(deadline)
				if left <= 0 {
					lastErr = context.DeadlineExceeded
					break
				}
			}
			// Budget the remaining time across remaining candidates and retries
			// so one slow mirror cannot consume the whole feed budget.
			steps := (len(candidates)-ci)*2 - attempt
			if steps < 1 {
				steps = 1
			}
			per := left / time.Duration(steps)
			if per < 500*time.Millisecond {
				per = left
			}
			ctx, cancel := context.WithTimeout(context.Background(), per)
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, candidate, nil)
			if err != nil {
				cancel()
				lastErr = err
				break
			}
			req.Header.Set("User-Agent", ua)
			req.Header.Set("Accept", "text/plain,application/json,*/*")
			resp, err := client.Do(req)
			if err != nil {
				cancel()
				lastErr = err
				continue
			}
			body, readErr := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
			resp.Body.Close()
			cancel()
			if readErr != nil {
				lastErr = readErr
				continue
			}
			if resp.StatusCode != http.StatusOK {
				lastErr = fmt.Errorf("http %d from %s", resp.StatusCode, candidate)
				break // HTTP error is not transient for fallback purposes
			}
			items := Parse(body)
			if len(items) == 0 {
				lastErr = fmt.Errorf("no sources parsed from %s", candidate)
				break
			}
			return items, nil
		}
		if time.Until(deadline) <= 0 {
			break
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("all feed candidates failed for %s", rawURL)
	}
	return nil, lastErr
}

// Parse detects json or line based lists and converts them to sources.
func Parse(data []byte) []model.Source {
	text := strings.TrimPrefix(string(data), "\ufeff")
	trimmed := strings.TrimSpace(text)
	if items, ok := parseStructured([]byte(trimmed)); ok {
		return items
	}
	// Upstream lists are sometimes Base64-wrapped JSON/TXT.
	if decoded, ok := decodeBase64(trimmed); ok {
		decodedText := strings.TrimSpace(strings.TrimPrefix(string(decoded), "\ufeff"))
		if items, ok := parseStructured([]byte(decodedText)); ok && len(items) > 0 {
			return items
		}
		if items := parseLines(decodedText); len(items) > 0 {
			return items
		}
	}
	return parseLines(text)
}

func parseStructured(data []byte) ([]model.Source, bool) {
	trimmed := strings.TrimSpace(string(data))
	if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
		return parseJSON([]byte(trimmed))
	}
	return nil, false
}

func decodeBase64(s string) ([]byte, bool) {
	s = strings.Join(strings.Fields(s), "")
	if len(s) < 16 {
		return nil, false
	}
	for _, enc := range []*base64.Encoding{
		base64.StdEncoding, base64.RawStdEncoding,
		base64.URLEncoding, base64.RawURLEncoding,
	} {
		decoded, err := enc.DecodeString(s)
		if err != nil || len(decoded) < 2 {
			continue
		}
		// Require printable output to avoid decoding arbitrary URLs.
		printable := true
		for _, b := range decoded {
			if b == 0 || (b < 0x09) || (b > 0x0d && b < 0x20 && b != 0x1b) {
				printable = false
				break
			}
		}
		if printable {
			return decoded, true
		}
	}
	return nil, false
}

type item struct {
	ID       string `json:"id"`
	Key      string `json:"key"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	API      string `json:"api"`
	BaseURL  string `json:"baseUrl"`
	Category string `json:"category"`
	Type     int    `json:"type"`
	Ext      any    `json:"ext"`
	Enabled  any    `json:"enabled"`
	Enabled2 any    `json:"isEnabled"`
	IsAdult  any    `json:"isAdult"`
	Adult    any    `json:"adult"`
}

// pluginOnly reports an entry this project cannot publish. A TVBox config mixes
// CMS sites (type 0 = XML, 1 = JSON) with Spider sites (type 3) and remote API
// sites (type 4); the latter two need a jar or a csp_* class and always fail a
// CMS probe. Importing them would fill the list with permanently dead rows, so
// they are dropped at parse time. Entries without a type (MoonTV api_site) are
// CMS endpoints and stay.
func (it item) pluginOnly() bool {
	if it.Type == 3 || it.Type == 4 {
		return true
	}
	switch v := it.Ext.(type) {
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return strings.HasSuffix(s, ".jar") || strings.Contains(s, "csp_")
	case map[string]any:
		for _, k := range []string{"jar", "spider", "cls"} {
			if s, ok := v[k].(string); ok && strings.TrimSpace(s) != "" {
				return true
			}
		}
	}
	return false
}

// disabled reports an explicit upstream kill switch. Public lists write the
// flag as true/false, 1/0, "true"/"false" or "yes"/"no"; nil means enabled.
func (it item) disabled() bool {
	for _, raw := range []any{it.Enabled, it.Enabled2} {
		switch v := raw.(type) {
		case bool:
			if !v {
				return true
			}
		case float64:
			if v == 0 {
				return true
			}
		case string:
			s := strings.ToLower(strings.TrimSpace(v))
			if s == "false" || s == "0" || s == "no" || s == "off" || s == "disabled" {
				return true
			}
		}
	}
	return false
}

// adultFlag reports an explicit adult marker (LibreTV lists use isAdult).
func (it item) adultFlag() bool {
	return truthy(it.IsAdult) || truthy(it.Adult)
}

func truthy(raw any) bool {
	switch v := raw.(type) {
	case bool:
		return v
	case float64:
		return v != 0
	case string:
		s := strings.ToLower(strings.TrimSpace(v))
		return s == "true" || s == "1" || s == "yes" || s == "on"
	}
	return false
}

func (it item) api() string {
	for _, v := range []string{it.API, it.URL, it.BaseURL} {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}

func (it item) label() string {
	for _, v := range []string{it.Name, it.Title, it.Key} {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func parseJSON(data []byte) ([]model.Source, bool) {
	var root any
	if err := json.Unmarshal(repairJSON(data), &root); err != nil {
		return nil, false
	}
	fromItems := func(raw []json.RawMessage) []model.Source {
		out := make([]model.Source, 0, len(raw))
		for _, r := range raw {
			var it item
			if json.Unmarshal(r, &it) != nil {
				continue
			}
			if it.disabled() || it.pluginOnly() {
				continue
			}
			api := it.api()
			if !usableURL(api) {
				continue
			}
			src := sourceWith(it.label(), it.Key, it.Category, api)
			if it.adultFlag() {
				src.Group = model.GroupAdult
			}
			out = append(out, src)
		}
		return out
	}

	rawElems := func(arr []any) []json.RawMessage {
		raw := make([]json.RawMessage, 0, len(arr))
		for _, e := range arr {
			if b, err := json.Marshal(e); err == nil {
				raw = append(raw, b)
			}
		}
		return raw
	}
	switch v := root.(type) {
	case []any:
		return fromItems(rawElems(v)), true
	case string:
		// Some feeds are a JSON string wrapping a Base64 or text list.
		decoded, ok := decodeBase64(v)
		if !ok {
			return nil, false
		}
		if items, ok := parseStructured(decoded); ok {
			return items, true
		}
		return parseLines(string(decoded)), true
	case map[string]any:
		// api_site / apiSite groups
		for _, name := range []string{"api_site", "apiSite", "sites_map"} {
			if m, ok := v[name].(map[string]any); ok {
				out := make([]model.Source, 0, len(m))
				// 必须按 key 排序：Go 的 map 遍历顺序随机，不排序会让同一次
				// 抓取产生不同顺序的源清单，进而让去重保留的条目每次翻跳，
				// 生成文件天天变动。
				keys := make([]string, 0, len(m))
				for key := range m {
					keys = append(keys, key)
				}
				sort.Strings(keys)
				for _, key := range keys {
					entry, ok := m[key].(map[string]any)
					if !ok {
						continue
					}
					var it item
					if b, err := json.Marshal(entry); err == nil {
						_ = json.Unmarshal(b, &it)
					}
					if it.disabled() || it.pluginOnly() {
						continue
					}
					api := it.api()
					if !usableURL(api) {
						continue
					}
					label := it.label()
					if label == "" {
						label = key
					}
					src := sourceWith(label, key, it.Category, api)
					if it.adultFlag() {
						src.Group = model.GroupAdult
					}
					out = append(out, src)
				}
				return out, true
			}
		}
		// arrays under sites / list / sources / data
		for _, name := range []string{"sites", "list", "sources", "data"} {
			if arr, ok := v[name].([]any); ok {
				return fromItems(rawElems(arr)), true
			}
		}
		// config wrappers such as {"api_sites": {...}} already covered above
		if arr, ok := v["api_sites"].([]any); ok {
			return fromItems(rawElems(arr)), true
		}
	}
	return nil, false
}

// repairJSON tolerates the two non-standard JSON habits common in hand-edited
// TVBox configs: // or /* */ comments (often used as section markers) and
// trailing commas. Both are removed outside string literals only, so URLs such
// as https://... inside values stay intact.
func repairJSON(data []byte) []byte {
	s := strings.TrimPrefix(string(data), "\ufeff")
	if !strings.Contains(s, "//") && !strings.Contains(s, "/*") && !strings.Contains(s, ",}") && !strings.Contains(s, ",]") && !strings.Contains(s, ", }") && !strings.Contains(s, ", ]") {
		return []byte(s)
	}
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
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '/' {
			for i < len(s) && s[i] != '\n' {
				i++
			}
			if i < len(s) {
				b.WriteByte('\n')
			}
			continue
		}
		if c == '/' && i+1 < len(s) && s[i+1] == '*' {
			i += 2
			for i+1 < len(s) && !(s[i] == '*' && s[i+1] == '/') {
				i++
			}
			i++
			continue
		}
		b.WriteByte(c)
	}
	out := b.String()
	// Drop trailing commas before a closing brace/bracket (whitespace allowed),
	// skipping string literals so values containing ",}" stay intact.
	var cleaned strings.Builder
	cleaned.Grow(len(out))
	inStr, escaped = false, false
	for i := 0; i < len(out); i++ {
		c := out[i]
		if inStr {
			cleaned.WriteByte(c)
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
			cleaned.WriteByte(c)
			continue
		}
		if c == ',' {
			j := i + 1
			for j < len(out) && (out[j] == ' ' || out[j] == '\t' || out[j] == '\r' || out[j] == '\n') {
				j++
			}
			if j < len(out) && (out[j] == '}' || out[j] == ']') {
				continue
			}
		}
		cleaned.WriteByte(c)
	}
	return []byte(cleaned.String())
}

func parseLines(text string) []model.Source {
	out := make([]model.Source, 0, 64)
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		// 支持 `名称|API` 与 `名称|API|类型|可用率` 两种竖线格式，
		// 多余列（如资源组的 json|99.999%）不能混进 API 地址。
		cols := strings.Split(line, "|")
		if len(cols) >= 2 && usableURL(strings.TrimSpace(cols[1])) {
			// already split
		} else if len(cols) == 1 {
			// Multi-repo TXT exports use "name,url" instead of "name|url".
			if parts := strings.SplitN(line, ",", 2); len(parts) == 2 &&
				usableURL(strings.TrimSpace(parts[1])) {
				cols = parts
			}
		}
		name, api := "", ""
		if len(cols) >= 2 {
			name = strings.TrimSpace(cols[0])
			api = strings.TrimSpace(cols[1])
		} else {
			api = strings.TrimSpace(cols[0])
		}
		api = strings.TrimRight(api, "/")
		if !usableURL(api) {
			continue
		}
		out = append(out, source(name, api))
	}
	return out
}

// usableURL accepts only absolute http/https URLs with a non-empty host and
// drops loopback placeholders (some TVBox configs inline 127.0.0.1 proxy
// routes that only work inside the config author's device).
func usableURL(raw string) bool {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || host == "0.0.0.0" {
		return false
	}
	return (scheme == "http" || scheme == "https") && host != ""
}

func source(name, api string) model.Source {
	return sourceWith(name, "", "", api)
}

// sourceWith classifies before cleaning the display name: markers such as 🔞
// and MoonTV map keys are stripped by cleanName, so they must be checked on
// the raw upstream labels.
func sourceWith(name, key, category, api string) model.Source {
	rawName := strings.TrimSpace(name)
	if rawName == "" {
		rawName = strings.TrimSpace(key)
	}
	group := GroupForFields(rawName, key, category)
	name = cleanName(name, api)
	return model.Source{
		Name:    name,
		API:     api,
		Group:   group,
		Enabled: true,
		Origin:  "feed",
	}
}

// cleanName strips the decorative prefixes and suffixes upstream lists use.
func cleanName(name, api string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return model.CleanDisplayName("", api)
	}
	var b strings.Builder
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == ' ' || r == '-' || r == '_' || r == '(' || r == ')' || r == '.' || r == ':' || r == '|' {
			b.WriteRune(r)
		}
	}
	cleaned := model.CleanDisplayName(b.String(), api)
	for trimmed := true; trimmed; {
		trimmed = false
		for _, s := range stripSuffix {
			if strings.HasSuffix(cleaned, s) && len([]rune(cleaned)) > len([]rune(s)) {
				cleaned = strings.TrimSpace(strings.TrimSuffix(cleaned, s))
				trimmed = true
			}
		}
	}
	if cleaned == "" {
		return model.CleanDisplayName("", api)
	}
	return cleaned
}

// GroupFor classifies a source label using the configured rules. Adult
// markers (成人 / NSFW / 🔞 and the well-known adult station names) are checked
// first, because those entries are published into the separate adult directory.
func GroupFor(name string) string {
	return GroupForFields(name, "", "")
}

// GroupForFields classifies by raw label, key and category fields. Restricted
// buckets (成人, then 18+) are evaluated first, because those entries are
// published into separate directories; 🔞 always means the explicit adult bucket.
func GroupForFields(name, key, category string) string {
	lowerName := strings.ToLower(name)
	lowerKey := strings.ToLower(key)
	lowerCat := strings.ToLower(category)
	if strings.Contains(lowerName, "🔞") || strings.Contains(lowerKey, "🔞") || strings.Contains(lowerCat, "🔞") {
		return model.GroupAdult
	}
	groupRulesMu.RLock()
	rules := groupRules
	groupRulesMu.RUnlock()
	// Restricted buckets are a safety boundary: honor their rules first even if
	// a user file put another rule ahead of them, and always check 成人 before
	// the softer 18+ bucket.
	for _, restricted := range []string{model.GroupAdult, model.GroupR18} {
		for _, rule := range rules {
			if strings.TrimSpace(rule.Group) != restricted {
				continue
			}
			if matchesRule(rule, lowerName, lowerKey, lowerCat) {
				return restricted
			}
		}
	}
	for _, rule := range rules {
		if model.IsRestrictedGroup(rule.Group) {
			continue
		}
		if matchesRule(rule, lowerName, lowerKey, lowerCat) {
			return rule.Group
		}
	}
	return "综合"
}

func matchesRule(rule model.GroupRule, lowerName, lowerKey, lowerCat string) bool {
	for _, w := range rule.Keywords {
		w = strings.ToLower(strings.TrimSpace(w))
		if w == "" {
			continue
		}
		if strings.Contains(lowerName, w) || strings.Contains(lowerKey, w) {
			return true
		}
	}
	for _, c := range rule.Categories {
		c = strings.ToLower(strings.TrimSpace(c))
		if c == "" {
			continue
		}
		if lowerCat == c || strings.Contains(lowerCat, c) {
			return true
		}
	}
	return false
}

// DefaultGroupConfig returns a copy of the built-in classification rules.
func DefaultGroupConfig() model.GroupConfig {
	cfg := defaultGroupConfig
	cfg.Groups = append([]string(nil), cfg.Groups...)
	cfg.Rules = append([]model.GroupRule(nil), cfg.Rules...)
	return cfg
}
