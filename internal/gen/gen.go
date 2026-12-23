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

// allowedGroups is the single source of truth for group labels. The defaults
// match sources/groups.json; main calls SetAllowedGroups with the configured
// list so custom groups in that file are accepted as well.
var allowedGroups = map[string]bool{
	"综合": true, "影视": true, "动漫": true, "综艺": true, "短剧": true,
	"18+": true, "成人": true, "少儿": true, "体育": true, "资讯": true, "纪录片": true,
	"4K": true, "其他": true,
}

// SetAllowedGroups replaces the accepted group vocabulary. Empty input is
// ignored so callers without a groups file keep the defaults.
func SetAllowedGroups(groups []string) {
	if len(groups) == 0 {
		return
	}
	m := make(map[string]bool, len(groups))
	for _, g := range groups {
		if g = strings.TrimSpace(g); g != "" {
			m[g] = true
		}
	}
	if len(m) > 0 {
		allowedGroups = m
	}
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

// IsAdultGroup reports whether a group label is the explicit adult bucket.
// Adult sources are not restricted: they are published with the same probe
// rules, into a separate directory and subscription link.
func IsAdultGroup(group string) bool { return model.IsAdultGroup(group) }

// IsR18Group reports whether a group label is the 18+ restricted bucket.
func IsR18Group(group string) bool { return model.IsR18Group(group) }

// IsRestrictedGroup reports whether a group must stay out of general configs.
func IsRestrictedGroup(group string) bool { return model.IsRestrictedGroup(group) }

// Bucket selects which published directory a source belongs to.
type Bucket int

const (
	BucketGeneral Bucket = iota
	BucketR18
	BucketAdult
)

// BucketOf maps a group label to its publication bucket.
func BucketOf(group string) Bucket {
	switch {
	case model.IsAdultGroup(group):
		return BucketAdult
	case model.IsR18Group(group):
		return BucketR18
	default:
		return BucketGeneral
	}
}

// SitesOf builds the general (non-restricted) site list shared by every
// published format: only sources that were positively verified (state ok) are
// included. status.json keeps the full picture, so nothing is lost.
func SitesOf(rep *model.Report) []model.Site {
	return sitesOf(rep, BucketGeneral)
}

// R18SitesOf builds the verified 18+ site list published under api/18plus/.
func R18SitesOf(rep *model.Report) []model.Site {
	return sitesOf(rep, BucketR18)
}

// AdultSitesOf builds the verified adult site list published under api/adult/.
func AdultSitesOf(rep *model.Report) []model.Site {
	return sitesOf(rep, BucketAdult)
}

// LiteSitesOf returns the strict subset of verified sites in one bucket:
// searchable, high historical success rate and not auto-blacklisted.
func LiteSitesOf(rep *model.Report, bucket Bucket) []model.Site {
	list := make([]model.Status, 0, len(rep.Sources))
	for _, s := range rep.Sources {
		if !s.Enabled || s.State != "ok" || s.Blacklisted || s.DuplicateOf != "" || BucketOf(s.Group) != bucket {
			continue
		}
		if s.Searchable && s.SuccessRate >= 0.8 {
			list = append(list, s)
		}
	}
	return sitesFromStatuses(list)
}

func sitesOf(rep *model.Report, bucket Bucket) []model.Site {
	list := make([]model.Status, 0, len(rep.Sources))
	for _, s := range rep.Sources {
		if s.Enabled && s.State == "ok" && !s.Blacklisted && s.DuplicateOf == "" && BucketOf(s.Group) == bucket {
			list = append(list, s)
		}
	}
	return sitesFromStatuses(list)
}

func sitesFromStatuses(list []model.Status) []model.Site {
	// Health score first (success rate, latency, searchability), then latency,
	// then name. Stable sources stay at the top of every client list.
	sort.SliceStable(list, func(i, j int) bool {
		if list[i].Score != list[j].Score {
			return list[i].Score > list[j].Score
		}
		if list[i].LatencyMs != list[j].LatencyMs {
			return list[i].LatencyMs < list[j].LatencyMs
		}
		return list[i].Name < list[j].Name
	})
	// Clean upstream noise and disambiguate repeated display names inside the
	// same bucket with their host, so every client list stays readable.
	names := make([]string, len(list))
	nameCount := make(map[string]int, len(list))
	for i, s := range list {
		names[i] = model.CleanDisplayName(s.Name, s.API)
		nameCount[names[i]]++
	}
	usedNames := make(map[string]bool, len(list))
	sites := make([]model.Site, 0, len(list))
	used := map[string]bool{}
	for i, s := range list {
		name := names[i]
		if nameCount[name] > 1 {
			host := model.HostLabel(s.API)
			candidate := fmt.Sprintf("%s (%s)", name, host)
			for n := 2; usedNames[candidate]; n++ {
				candidate = fmt.Sprintf("%s (%s %d)", name, host, n)
			}
			name = candidate
		}
		usedNames[name] = true
		sites = append(sites, model.Site{
			Key:         keyOf(s.ID, name, s.API, used, false),
			Name:        name,
			Type:        1,
			API:         s.API,
			Searchable:  boolInt(s.Searchable),
			QuickSearch: boolInt(s.Searchable),
			Filterable:  1,
			Ext:         "",
			Group:       groupOf(s.Group),
			Tags:        append([]string(nil), s.Tags...),
		})
	}
	return sites
}

// GroupSites returns verified non-restricted sites of one group or content tag,
// used for the per-category TVBox configs. A source tagged "4K" is listed in
// the 4K category even when its primary group is 综合.
func GroupSites(rep *model.Report, group string) []model.Site {
	list := make([]model.Status, 0, len(rep.Sources))
	for _, s := range rep.Sources {
		if !s.Enabled || s.State != "ok" || s.Blacklisted || s.DuplicateOf != "" || IsRestrictedGroup(s.Group) {
			continue
		}
		if groupOf(s.Group) == group || hasTag(s.Tags, group) {
			list = append(list, s)
		}
	}
	return sitesFromStatuses(list)
}

func hasTag(tags []string, want string) bool {
	for _, t := range tags {
		if strings.EqualFold(strings.TrimSpace(t), want) {
			return true
		}
	}
	return false
}

// CategorySlug returns the URL/file-safe slug for a group label.
func CategorySlug(group string) string {
	if s, ok := CategorySlugs[group]; ok {
		return s
	}
	var b strings.Builder
	for _, r := range group {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else if r >= 'A' && r <= 'Z' {
			b.WriteRune(r + 32)
		}
	}
	if s := b.String(); s != "" {
		return s
	}
	return fmt.Sprintf("group-%08x", crc32.ChecksumIEEE([]byte(group)))
}

// ValidGroup reports whether g is in the configured group vocabulary.
func ValidGroup(g string) bool { return allowedGroups[g] }

// AllowedGroupsList returns the configured group labels in a stable order.
func AllowedGroupsList() []string {
	out := make([]string, 0, len(allowedGroups))
	for g := range allowedGroups {
		out = append(out, g)
	}
	sort.Strings(out)
	return out
}

var CategorySlugs = map[string]string{
	"综合": "general", "影视": "video", "动漫": "anime", "综艺": "variety",
	"短剧": "short", "少儿": "kids", "体育": "sports", "资讯": "news",
	"纪录片": "documentary", "4K": "4k", "其他": "other",
}

// CategoryEnglish maps group labels to English display names used in indexes.
var CategoryEnglish = map[string]string{
	"综合": "General", "影视": "Movies & TV", "动漫": "Anime", "综艺": "Variety",
	"短剧": "Short Drama", "少儿": "Kids", "体育": "Sports", "资讯": "News",
	"纪录片": "Documentary", "4K": "4K / UHD", "其他": "Other",
}

// Healthy renders a healthy.json from the verified entries of one bucket.
// Sorted by latency, so a script can take the first N without parsing the
// full report.
func Healthy(rep *model.Report, updatedAt string, sites []model.Site) *model.Healthy {
	byAPI := make(map[string]model.Status, len(rep.Sources))
	for _, s := range rep.Sources {
		byAPI[s.API] = s
	}
	out := &model.Healthy{UpdatedAt: updatedAt, Total: len(sites), Sites: make([]model.HealthySite, 0, len(sites))}
	for _, s := range sites {
		st := byAPI[s.API]
		out.Sites = append(out.Sites, model.HealthySite{
			Name:           s.Name,
			API:            s.API,
			Group:          s.Group,
			LatencyMs:      st.LatencyMs,
			Vods:           st.Vods,
			Searchable:     st.Searchable,
			Playable:       st.Playable,
			Tags:           append([]string(nil), st.Tags...),
			Score:          st.Score,
			Priority:       st.Priority,
			SuccessRate:    st.SuccessRate,
			Whitelisted:    st.Whitelisted,
			Pinned:         st.Pinned,
			ScoreBreakdown: st.ScoreParts,
		})
	}
	return out
}

// TVBox builds the single-repository config consumable by TVBox / 影视仓.
// type 1 = CMS JSON API (no jar). Both TVBox and 影视仓 share this kernel and
// expect type 1 for Apple CMS provide/vod endpoints; type 3 means a Spider
// plugin and needs a csp_* class + jar, so it must NOT be used here.
func TVBox(sites []model.Site, lives []model.Live) *model.TVBox {
	liveList := make([]model.TVBoxLive, 0, len(lives))
	for _, l := range lives {
		if !l.Enabled || strings.TrimSpace(l.URL) == "" {
			continue
		}
		liveType := 0
		if strings.HasSuffix(strings.ToLower(strings.SplitN(l.URL, "?", 2)[0]), ".m3u") ||
			strings.HasSuffix(strings.ToLower(strings.SplitN(l.URL, "?", 2)[0]), ".m3u8") {
			liveType = 1
		}
		group := l.Key
		if group == "" {
			group = "live"
		}
		liveList = append(liveList, model.TVBoxLive{
			Group: group,
			Name:  l.Name,
			Type:  liveType,
			URL:   l.URL,
			UA:    l.UA,
			EPG:   l.EPG,
			Logo:  l.Logo,
		})
	}
	return &model.TVBox{
		Sites:   sites,
		Lives:   liveList,
		Parses:  []any{},
		Flags:   []string{"youku", "qq", "iqiyi", "qiyi", "letv", "sohu", "tudou", "pptv", "mgtv", "wasu", "bilibili"},
		Version: "1.0",
	}
}

// Base58Encode encodes data with the Bitcoin base58 alphabet, used by
// MoonTV/LunaTV style subscription links.
func Base58Encode(data []byte) string {
	const alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"
	if len(data) == 0 {
		return ""
	}
	// base58 long division on a little-endian digit slice
	var digits []byte
	for _, b := range data {
		carry := int(b)
		for i := 0; i < len(digits); i++ {
			carry += int(digits[i]) << 8
			digits[i] = byte(carry % 58)
			carry /= 58
		}
		for carry > 0 {
			digits = append(digits, byte(carry%58))
			carry /= 58
		}
	}
	leadingZeros := 0
	for leadingZeros < len(data) && data[leadingZeros] == 0 {
		leadingZeros++
	}
	var sb strings.Builder
	for i := 0; i < leadingZeros; i++ {
		sb.WriteByte(alphabet[0])
	}
	for i := len(digits) - 1; i >= 0; i-- {
		sb.WriteByte(alphabet[digits[i]])
	}
	return sb.String()
}

// AppendCheck appends one check point and keeps only the newest limit points.
func AppendCheck(prev []model.Check, ok bool, ms int, now time.Time, limit int) []model.Check {
	state := "down"
	if ok {
		state = "ok"
	}
	return AppendCheckState(prev, state, ms, now, limit)
}

// AppendCheckState stores the full observation state: "limited" observations
// are neutral and never extend the consecutive-failure streak.
func AppendCheckState(prev []model.Check, state string, ms int, now time.Time, limit int) []model.Check {
	out := append(append([]model.Check{}, prev...), model.Check{
		T:       now.UTC().Format("2006-01-02T15:04:05Z07:00"),
		OK:      state == "ok",
		Limited: state == "limited",
		Ms:      ms,
	})
	if limit > 0 && len(out) > limit {
		out = out[len(out)-limit:]
	}
	return out
}

// MarshalJSON renders v exactly like WriteJSON so encoded subscriptions are
// byte-identical to the published JSON file.
func MarshalJSON(v any) ([]byte, error) { return encode(v) }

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

// WriteTextIfChanged writes text only when it differs from the existing file.
func WriteTextIfChanged(path, text string) (bool, error) {
	if old, err := os.ReadFile(path); err == nil && string(old) == text {
		return false, nil
	}
	return true, writeFile(path, []byte(text))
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
