// Package mirror builds the public subscription urls of each artifact.
// Routes are ordered by a static preference and can be re-ordered at runtime
// from measured latency (main probes them before publishing mirror.json).
package mirror

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/looomix/tvbox-configs/internal/model"
)

// defaultOrder is the preference used before any measurement. Both the
// gh-proxy endpoint and jsDelivr are public, credential-free mirrors of the
// same public repository.
var (
	defaultOrder = []string{"gh-proxy 加速", "jsDelivr CDN", "Raw 直连", "ghproxy 加速", "ghfast 加速"}

	orderMu sync.RWMutex
	order   = append([]string(nil), defaultOrder...)
)

func buildRoutes(owner, repo, branch, file string) map[string]model.Mirror {
	raw := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", owner, repo, branch, file)
	jsd := fmt.Sprintf("https://gcore.jsdelivr.net/gh/%s/%s@%s/%s", owner, repo, branch, file)
	return map[string]model.Mirror{
		"gh-proxy 加速":  {Name: "gh-proxy 加速", Kind: "primary", URL: "https://gh-proxy.com/" + raw},
		"jsDelivr CDN": {Name: "jsDelivr CDN", Kind: "backup", URL: jsd},
		"Raw 直连":       {Name: "Raw 直连", Kind: "backup", URL: raw},
		"ghproxy 加速":   {Name: "ghproxy 加速", Kind: "backup", URL: "https://ghproxy.net/" + raw},
		"ghfast 加速":    {Name: "ghfast 加速", Kind: "backup", URL: "https://ghfast.top/" + raw},
	}
}

// SetOrder installs a preferred route order (unknown names are ignored).
func SetOrder(names []string) {
	known := map[string]bool{}
	for _, n := range defaultOrder {
		known[n] = true
	}
	seen := map[string]bool{}
	var next []string
	for _, n := range names {
		if known[n] && !seen[n] {
			next = append(next, n)
			seen[n] = true
		}
	}
	for _, n := range defaultOrder {
		if !seen[n] {
			next = append(next, n)
		}
	}
	orderMu.Lock()
	order = next
	orderMu.Unlock()
}

// ResetOrder restores the static default order.
func ResetOrder() { SetOrder(defaultOrder) }

// List returns the available routes, preferred one first.
func List(owner, repo, branch, file string) []model.Mirror {
	orderMu.RLock()
	names := append([]string(nil), order...)
	orderMu.RUnlock()
	routes := buildRoutes(owner, repo, branch, file)
	ms := make([]model.Mirror, 0, len(names))
	for _, n := range names {
		if m, ok := routes[n]; ok {
			ms = append(ms, m)
		}
	}
	if len(ms) > 0 {
		ms[0].Kind = "primary"
		for i := 1; i < len(ms); i++ {
			if ms[i].Kind == "primary" {
				ms[i].Kind = "backup"
			}
		}
	}
	return ms
}

// Group wraps every route of one artifact with its label.
func Group(owner, repo, branch, file, label, kind string) model.MirrorGroup {
	ms := List(owner, repo, branch, file)
	primary := ""
	if len(ms) > 0 {
		primary = ms[0].URL
	}
	return model.MirrorGroup{
		File:    file,
		Label:   label,
		Kind:    kind,
		Primary: primary,
		Mirrors: ms,
	}
}

// Index is the public entry point: it carries the publish time and every route
// of the TVBox config, matching the multi-repo TXT and mirror.json exactly.
func Index(owner, repo, branch, file, updatedAt, name string) *model.Index {
	ms := List(owner, repo, branch, file)
	urls := make([]model.IndexEntry, 0, len(ms))
	for _, m := range ms {
		urls = append(urls, model.IndexEntry{Name: m.Name, URL: m.URL})
	}
	return &model.Index{Name: name, UpdatedAt: updatedAt, Urls: urls}
}

// Probe fetches one existing artifact through every route, records latency
// and success, and re-orders future listings so reachable routes come first
// (fastest first, default preference preserved on ties/failures).
func Probe(c *http.Client, owner, repo, branch, file string) []model.MirrorStatus {
	ms := List(owner, repo, branch, file)
	statuses := make([]model.MirrorStatus, 0, len(ms))
	type measured struct {
		name string
		idx  int
		ms   int
		ok   bool
	}
	results := make([]measured, 0, len(ms))
	for i, m := range ms {
		start := time.Now()
		st := model.MirrorStatus{Name: m.Name, URL: m.URL}
		req, err := http.NewRequest(http.MethodGet, m.URL, nil)
		if err == nil {
			req.Header.Set("User-Agent", "TVbox-Configs mirror probe")
			resp, err2 := c.Do(req)
			if err2 == nil {
				_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
				resp.Body.Close()
				if resp.StatusCode == http.StatusOK {
					st.OK = true
				} else {
					st.Reason = fmt.Sprintf("http %d", resp.StatusCode)
				}
			} else {
				st.Reason = shortErr(err2)
			}
		} else {
			st.Reason = shortErr(err)
		}
		st.LatencyMs = int(time.Since(start).Milliseconds())
		statuses = append(statuses, st)
		results = append(results, measured{name: m.Name, idx: i, ms: st.LatencyMs, ok: st.OK})
	}
	var good []measured
	for _, r := range results {
		if r.ok {
			good = append(good, r)
		}
	}
	if len(good) > 0 {
		sort.SliceStable(good, func(i, j int) bool {
			if good[i].ms != good[j].ms {
				return good[i].ms < good[j].ms
			}
			return good[i].idx < good[j].idx
		})
		next := make([]string, 0, len(results))
		for _, g := range good {
			next = append(next, g.name)
		}
		for _, r := range results {
			if !r.ok {
				next = append(next, r.name)
			}
		}
		SetOrder(next)
	}
	return statuses
}

func shortErr(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if len(s) > 160 {
		s = s[:160]
	}
	return strings.TrimSpace(s)
}
