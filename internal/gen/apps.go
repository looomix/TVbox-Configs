package gen

import (
	"net/url"
	"strings"

	"github.com/looomix/tvbox-configs/internal/model"
)

// ClientSource is one superset entry accepted by OuonnkiTV, KVideo and LibreTV.
// Each client reads the fields it knows and ignores the rest, so all three can
// subscribe to the same file.
type ClientSource struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	URL       string `json:"url"`
	BaseURL   string `json:"baseUrl"`
	DetailURL string `json:"detailUrl"`
	Timeout   int    `json:"timeout"`
	Group     string `json:"group"`
	Enabled   bool   `json:"enabled"`
	IsEnabled bool   `json:"isEnabled"`
}

// siteRoot keeps only scheme + host of an API url. LibreTV / OuonnkiTV use the
// detail field as the site root for scraping detail pages when the list API
// does not return play urls; pointing it at the API root is wrong.
func siteRoot(api string) string {
	u, err := url.Parse(api)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host
}

// ClientList builds the shared list for the three JSON-array clients.
func ClientList(sites []model.Site) []ClientSource {
	used := map[string]bool{}
	out := make([]ClientSource, 0, len(sites))
	for _, s := range sites {
		api := strings.TrimRight(s.API, "/")
		out = append(out, ClientSource{
			ID:        keyOf(s.Key, s.Name, s.API, used, true),
			Name:      s.Name,
			URL:       api,
			BaseURL:   api,
			DetailURL: siteRoot(api),
			Timeout:   5000,
			Group:     "normal",
			Enabled:   true,
			IsEnabled: true,
		})
	}
	return out
}

// BuildArtifacts maps each published config file to its content for one
// bucket (full/lite, general/18+/adult). adult marks the bucket so LibreTV sets
// isAdult correctly. libretv.json serves LibreTV/EchoTV and list.json serves
// OuonnkiTV/KVideo (the formats are byte-identical, so no alias duplicates).
func BuildArtifacts(sites []model.Site, lives []model.Live, adult bool, stamp string) map[string]any {
	return map[string]any{
		"tvbox.json":   TVBox(sites, lives),
		"moontv.json":  MoonTV(sites, lives),
		"libretv.json": LibreTV(sites, lives, adult, stamp),
		"list.json":    ClientList(sites),
	}
}

// Labels are the human readable titles used by mirror.json. Adults are
// labelled separately in writeBucket.
var Labels = map[string]string{
	"tvbox.json":        "TVBox / YSC single config (type 1)",
	"moontv.json":       "MoonTV / LunaTV / KatelyaTV / DecoTV / MoonTVPlus sources",
	"libretv.json":      "LibreTV / EchoTV source list (with live sources)",
	"list.json":         "OuonnkiTV / KVideo / LibreTV shared source list",
	"sources.txt":       "Plain text source list (paste to import)",
	"tvbox.txt":         "TVBox / YSC multi-repo TXT entry",
	"healthy.json":      "Healthy source report (scripts / dashboards, not a client config)",
	"base58/moontv.txt": "MoonTV Base58 subscription",
}
