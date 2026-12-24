package gen

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/looomix/tvbox-configs/internal/model"
)

// pathNoise are the segments that only carry request parameters of one and the
// same endpoint (/api.php/provide/vod, /api.php/provide/vod/at/xml, …).
var pathNoise = map[string]bool{
	"api.php": true, "index.php": true, "at": true, "from": true, "xml": true, "json": true,
	"ac": true, "wd": true, "pg": true, "p": true, "t": true, "h": true, "ids": true, "page": true,
}

// pathParams are keys whose next segment is just the value of that parameter,
// e.g. /provide/vod/from/jinyingm3u8/at/xml: the source name and the format are
// not part of the station identity.
var pathParams = map[string]bool{
	"from": true, "at": true, "ac": true, "wd": true, "pg": true, "p": true, "t": true,
	"h": true, "ids": true, "page": true,
}

// PathKey keeps the first three identity segments of a path. Parameter keys and
// their values are skipped, so the many ways of writing one CMS library
// (/api.php/provide/vod, /provide/vod/from/x, /provide/vod/from/x/at/json) all
// collapse to provide/vod, while genuinely different paths on one host stay apart.
func PathKey(rawPath string) string {
	path := strings.ToLower(strings.Trim(strings.TrimSpace(rawPath), "/"))
	if path == "" {
		return ""
	}
	segs := strings.Split(path, "/")
	kept := make([]string, 0, 3)
	for i := 0; i < len(segs); i++ {
		seg := segs[i]
		if seg == "" || pathNoise[seg] {
			// a parameter key swallows its value
			if pathParams[seg] {
				i++
			}
			continue
		}
		kept = append(kept, seg)
		if len(kept) == 3 {
			break
		}
	}
	return strings.Join(kept, "/")
}

// NormalizeAPI builds the dedupe key: scheme, www, port, case and trailing
// slashes are ignored; host and path prefix decide which station it is.
func NormalizeAPI(raw string) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Host == "" {
		return strings.ToLower(strings.TrimSpace(raw))
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	// proxy style endpoints (…?url=…) may serve different stations on one host
	if target := u.Query().Get("url"); target != "" {
		if t, err := url.Parse(strings.TrimSpace(target)); err == nil && t.Host != "" {
			key := host + "|" + strings.TrimPrefix(strings.ToLower(t.Hostname()), "www.")
			if path := PathKey(t.Path); path != "" {
				key += "/" + path
			}
			return key
		}
	}
	if path := PathKey(u.Path); path != "" {
		return host + "/" + path
	}
	return host
}

// Dedupe removes repeated api endpoints, keeps the first occurrence (manual
// entries are ordered before scraped ones) and makes ids and names unique.
func Dedupe(list []model.Source) ([]model.Source, int) {
	index := make(map[string]int, len(list))
	names := make(map[string]int, len(list))
	ids := make(map[string]bool, len(list))
	out := make([]model.Source, 0, len(list))
	removed := 0
	addAlias := func(dst *model.Source, alias string) {
		alias = strings.TrimSpace(alias)
		if alias == "" || alias == dst.API {
			return
		}
		for _, a := range dst.Aliases {
			if a == alias {
				return
			}
		}
		if len(dst.Aliases) < 4 {
			dst.Aliases = append(dst.Aliases, alias)
		}
	}
	mergeAliases := func(dst *model.Source, src model.Source) {
		// Only keep alternates that map to the same endpoint identity; this
		// preserves failover URLs without mixing unrelated stations.
		if NormalizeAPI(src.API) == NormalizeAPI(dst.API) && strings.TrimSpace(src.API) != strings.TrimSpace(dst.API) {
			addAlias(dst, src.API)
		}
		for _, a := range src.Aliases {
			if NormalizeAPI(a) == NormalizeAPI(dst.API) {
				addAlias(dst, a)
			}
		}
	}

	for _, s := range list {
		key := NormalizeAPI(s.API)
		if key == "" {
			removed++
			continue
		}
		if idx, ok := index[key]; ok {
			mergeAliases(&out[idx], s)
			removed++
			continue
		}
		index[key] = len(out)

		name := sanitizeLine(s.Name)
		if name == "" {
			name = HostOf(s.API)
		}
		s.API = strings.TrimSpace(s.API)
		if s.Aliases != nil {
			cleaned := make([]string, 0, len(s.Aliases))
			for _, a := range s.Aliases {
				a = strings.TrimSpace(a)
				if a != "" && a != s.API && NormalizeAPI(a) == key {
					cleaned = append(cleaned, a)
				}
			}
			s.Aliases = cleaned
			if len(s.Aliases) == 0 {
				s.Aliases = nil
			}
		}
		lower := strings.ToLower(name)
		names[lower]++
		if names[lower] > 1 {
			name = fmt.Sprintf("%s (%s %d)", name, HostOf(s.API), names[lower])
		}

		id := strings.TrimSpace(s.ID)
		if id == "" {
			id = IDFor(s.API)
		}
		base := id
		for i := 2; ids[id]; i++ {
			id = fmt.Sprintf("%s-%d", base, i)
		}
		ids[id] = true

		s.ID = id
		s.Name = name
		if s.Group == "" {
			s.Group = "综合"
		}
		out = append(out, s)
	}
	return out, removed
}
