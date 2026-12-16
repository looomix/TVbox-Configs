// Package gen turns the source list and probe results into the published
// artifacts (TVBox config, MoonTV config, plain text list, reports).
package gen

import (
	"encoding/json"
	"fmt"
	"hash/crc32"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/looomix/tvbox-configs/internal/model"
)

// allowedGroups is the single source of truth for group labels. It must match
// feed.GroupFor exactly: when the two lists drifted apart, every 成人 / 少儿 /
// 体育 / 资讯 source was silently rewritten to 综合 on publish and the admin
// page filter no longer found its own groups.
var allowedGroups = map[string]bool{
	"综合": true, "影视": true, "动漫": true, "综艺": true, "短剧": true,
	"成人": true, "少儿": true, "体育": true, "资讯": true, "其他": true,
}

func boolInt(v bool) int {
	if v {
		return 1
	}
	return 0
}

func groupOf(g string) string {
	g = strings.TrimSpace(g)
	if allowedGroups[g] {
		return g
	}
	return "综合"
}

// HostOf returns the lowercased hostname without a leading www.
func HostOf(api string) string {
	u, err := url.Parse(strings.TrimSpace(api))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
}

// IDFor builds a stable id from the api url, so history survives re-runs.
func IDFor(api string) string {
	host := HostOf(api)
	var b strings.Builder
	for _, r := range strings.ToLower(host) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			b.WriteRune(r)
		}
	}
	slug := strings.Trim(b.String(), "-")
	if slug == "" {
		slug = "source"
	}
	return fmt.Sprintf("%s-%04x", slug, crc32.ChecksumIEEE([]byte(NormalizeAPI(api)))%0x10000)
}

func keyOf(id, name, api string, used map[string]bool, strict bool) string {
	base := strings.ToLower(strings.TrimSpace(id))
	if base == "" {
		base = strings.ToLower(strings.TrimSpace(name))
	}
	if base == "" {
		base = HostOf(api)
	}
	var b strings.Builder
	for _, r := range base {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || (!strict && r == '-') {
			b.WriteRune(r)
		}
	}
	k := strings.Trim(b.String(), "-")
	if k == "" {
		k = "cms"
	}
	keyBase := k
	for i := 2; used[k]; i++ {
		k = fmt.Sprintf("%s%d", keyBase, i)
	}
	used[k] = true
	return k
}

// restrictedGroups lists the group labels that must not reach a client-facing
// artifact by default. A ready-to-import config carrying adult endpoints is a
// distribution act, so the safe default is to keep those entries in the source
// library only, where they stay editable but are never published.
var restrictedGroups = map[string]bool{
	"成人": true,
}

// IncludeAdult lifts the default exclusion. It is set once from the command
// line (-allow-adult) or TVBOX_ALLOW_ADULT=1; packages that never call it get
// the safe behaviour.
var IncludeAdult bool

// Restricted reports whether a group label is excluded from published artifacts.
func Restricted(group string) bool {
	if IncludeAdult {
		return false
	}
	return restrictedGroups[strings.TrimSpace(group)]
}

// SitesOf builds the site list shared by every published format: only sources
// that were positively verified (state ok) are included, and restricted groups
// are dropped unless the operator opted in. status.json keeps the full picture
// for the admin page, so nothing is lost from the source library.
func SitesOf(rep *model.Report) []model.Site {
	list := make([]model.Status, 0, len(rep.Sources))
	for _, s := range rep.Sources {
		if s.Enabled && s.State == "ok" && !Restricted(s.Group) {
			list = append(list, s)
		}
	}
	// Fastest first: every client shows this order, so the top of the list is
	// the responsive part of the subscription.
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].LatencyMs != list[j].LatencyMs {
			return list[i].LatencyMs < list[j].LatencyMs
		}
		return list[i].Name < list[j].Name
	})
	sites := make([]model.Site, 0, len(list))
	used := map[string]bool{}
	for _, s := range list {
		sites = append(sites, model.Site{
			Key:  keyOf(s.ID, s.Name, s.API, used, false),
			Name: s.Name,
			// All sources here are Apple CMS provide/vod JSON endpoints.
			// In TVBox, type 1 = CMS JSON API; type 3 = Spider plugin (needs a
			// csp_* class + jar). Using 3 makes the app load these as plugins
			// and show empty lists, so it must be 1.
			Type:        1,
			API:         s.API,
			Searchable:  boolInt(s.Searchable),
			QuickSearch: boolInt(s.Searchable),
			Filterable:  1,
			Ext:         "",
			Group:       groupOf(s.Group),
		})
	}
	return sites
}

// Healthy renders api/healthy.json from the verified entries. Sorted by
// latency, so a script can take the first N without parsing the full report.
func Healthy(rep *model.Report, updatedAt string) *model.Healthy {
	sites := SitesOf(rep)
	byAPI := make(map[string]model.Status, len(rep.Sources))
	for _, s := range rep.Sources {
		byAPI[s.API] = s
	}
	out := &model.Healthy{UpdatedAt: updatedAt, Total: len(sites), Sites: make([]model.HealthySite, 0, len(sites))}
	for _, s := range sites {
		st := byAPI[s.API]
		out.Sites = append(out.Sites, model.HealthySite{
			Name:       s.Name,
			API:        s.API,
			Group:      s.Group,
			LatencyMs:  st.LatencyMs,
			Vods:       st.Vods,
			Searchable: st.Searchable,
		})
	}
	return out
}

// TVBox builds the single-repository config consumable by TVBox / 影视仓.
// type 1 = CMS JSON API (no jar). Both TVBox and 影视仓 share this kernel and
// expect type 1 for Apple CMS provide/vod endpoints; type 3 means a Spider
// plugin and needs a csp_* class + jar, so it must NOT be used here.
func TVBox(sites []model.Site) *model.TVBox {
	return &model.TVBox{
		Sites:   sites,
		Lives:   []any{},
		Parses:  []any{},
		Flags:   []string{"youku", "qq", "iqiyi", "qiyi", "letv", "sohu", "tudou", "pptv", "mgtv", "wasu", "bilibili"},
		Version: "1.0",
	}
}

// AppendCheck appends one check point and keeps only the newest limit points.
func AppendCheck(prev []model.Check, ok bool, ms int, now time.Time, limit int) []model.Check {
	out := append(append([]model.Check{}, prev...), model.Check{
		T:  now.Format("2006-01-02T15:04:05Z07:00"),
		OK: ok,
		Ms: ms,
	})
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

// WriteJSON writes v with indentation through a temp file so runs never leave
// half written artifacts behind.
func WriteJSON(path string, v any) error {
	data, err := encode(v)
	if err != nil {
		return err
	}
	return writeFile(path, data)
}

// WriteJSONIfChanged writes v only when the bytes differ, and reports a change.
func WriteJSONIfChanged(path string, v any) (bool, error) {
	data, err := encode(v)
	if err != nil {
		return false, err
	}
	if old, err := os.ReadFile(path); err == nil && string(old) == string(data) {
		return false, nil
	}
	return true, writeFile(path, data)
}

// WriteText writes a plain text artifact.
func WriteText(path, text string) error {
	return writeFile(path, []byte(text))
}

func encode(v any) ([]byte, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func ReadJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
