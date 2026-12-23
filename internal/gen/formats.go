package gen

import (
	"fmt"
	"strings"

	"github.com/looomix/tvbox-configs/internal/model"
)

// MoonTV builds the MoonTV / LunaTV config.json shape (api_site + lives), so
// its 视频源配置 page can import or paste this file directly. The lives map is
// accepted by MoonTV / LunaTV builds that support live TV config.
func MoonTV(sites []model.Site, lives []model.Live) *model.MoonConfig {
	used := map[string]bool{}
	apiSite := make(map[string]model.MoonSite, len(sites))
	for _, s := range sites {
		key := keyOf(s.Key, s.Name, s.API, used, true)
		apiSite[key] = model.MoonSite{Name: s.Name, API: s.API, Detail: siteRoot(s.API)}
	}
	liveMap := make(map[string]model.MoonLive, len(lives))
	liveUsed := map[string]bool{}
	for _, l := range lives {
		if !l.Enabled || strings.TrimSpace(l.URL) == "" {
			continue
		}
		key := keyOf(l.Key, l.Name, l.URL, liveUsed, true)
		liveMap[key] = model.MoonLive{Name: l.Name, URL: l.URL, UA: l.UA, EPG: l.EPG}
	}
	return &model.MoonConfig{CacheTime: 7200, APISite: apiSite, Lives: liveMap}
}

// LibreTV builds the LibreTV-SourceList payload consumed by LibreTV and its
// forks (EchoTV, LibreSpark variants). Adult lists are flagged so clients can
// filter them independently.
func LibreTV(sites []model.Site, lives []model.Live, adult bool, stamp string) *model.LibreTVConfig {
	day := stamp
	if len(day) >= 10 {
		day = day[:10]
	}
	out := &model.LibreTVConfig{
		Name:         "TVbox-Configs",
		Version:      1,
		SnapshotDate: day,
		PreparedDate: day,
		Sources:      make([]model.LibreSource, 0, len(sites)),
		LiveSources:  make([]model.LibreLive, 0, len(lives)),
	}
	for _, s := range sites {
		out.Sources = append(out.Sources, model.LibreSource{
			Name:    s.Name,
			URL:     s.API,
			Detail:  siteRoot(s.API),
			IsAdult: adult,
		})
	}
	for _, l := range lives {
		if !l.Enabled || strings.TrimSpace(l.URL) == "" {
			continue
		}
		out.LiveSources = append(out.LiveSources, model.LibreLive{Name: l.Name, URL: l.URL})
	}
	return out
}

// TXT builds the `名称|API|类型|状态` plain text list, importable by MoonTV,
// TVBox tooling and anything else that eats simple line lists. Live playlist
// URLs are listed as comments at the top so the format stays import-compatible.
func TXT(sites []model.Site, lives []model.Live) string {
	var b strings.Builder
	b.WriteString("# TVbox-Configs verified video sources\n")
	for _, l := range lives {
		if l.Enabled && strings.TrimSpace(l.URL) != "" {
			b.WriteString("# Live: " + sanitizeLine(l.Name) + "|" + sanitizeLine(l.URL) + "\n")
		}
	}
	b.WriteString(fmt.Sprintf("# %d entries; format: name|API|type|status\n", len(sites)))
	for _, s := range sites {
		b.WriteString(fmt.Sprintf("%s|%s|json|verified\n", sanitizeLine(s.Name), s.API))
	}
	return b.String()
}

func sanitizeLine(s string) string {
	s = strings.NewReplacer("|", "-", "\r", " ", "\n", " ", "\t", " ").Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 80 {
		s = string(r[:80])
	}
	return strings.TrimSpace(s)
}
