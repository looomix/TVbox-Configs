// Package mirror builds the public subscription urls of each artifact.
// ghproxy is the primary route; jsDelivr is intentionally not used.
package mirror

import (
	"fmt"

	"github.com/looomix/tvbox-configs/internal/model"
)

// List returns the available routes, preferred one first.
func List(owner, repo, branch, file string) []model.Mirror {
	raw := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", owner, repo, branch, file)
	ms := []model.Mirror{
		{Name: "ghproxy 加速", Kind: "primary", URL: "https://ghproxy.net/" + raw},
		{Name: "gh-proxy 加速", Kind: "backup", URL: "https://gh-proxy.org/" + raw},
		{Name: "ghfast 加速", Kind: "backup", URL: "https://ghfast.top/" + raw},
		{Name: "Raw 直连", Kind: "backup", URL: raw},
	}
	return ms
}

// Group wraps every route of one artifact with its label.
func Group(owner, repo, branch, file, label, kind string) model.MirrorGroup {
	ms := List(owner, repo, branch, file)
	return model.MirrorGroup{
		File:    file,
		Label:   label,
		Kind:    kind,
		Primary: ms[0].URL,
		Mirrors: ms,
	}
}

// Index is the public entry point: it carries the publish time and every route
// of the TVBox config, matching the multi-repo TXT and mirror.json exactly.
func Index(owner, repo, branch, file, updatedAt string) *model.Index {
	ms := List(owner, repo, branch, file)
	urls := make([]model.IndexEntry, 0, len(ms))
	for _, m := range ms {
		urls = append(urls, model.IndexEntry{Name: m.Name, URL: m.URL})
	}
	return &model.Index{
		Name:      "TVbox-Configs 订阅总入口",
		UpdatedAt: updatedAt,
		Urls:      urls,
	}
}
