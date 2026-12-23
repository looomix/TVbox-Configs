package model

import (
	"net/url"
	"regexp"
	"strings"
)

var (
	reTrailingIndex = regexp.MustCompile(`\s*\(([^()\s]+)\s+\d+\)\s*$`)
	reLatencyPrefix = regexp.MustCompile(`^\d+(?:\.\d+)?\s*ms\S*\s+`)
	reGenericPrefix = regexp.MustCompile(`^(影视|电影|直播)\s+`)
	reTrailingNoise = regexp.MustCompile(`(?i)\s*(?:采集站?|已修复|API[快中慢]|[0-9]{3,4}P[中低高]?|-?\s*NSFW)\s*$`)
	reHuangSuffix   = regexp.MustCompile(`\s*(资源站)黄$`)
	reSpaces        = regexp.MustCompile(`\s+`)
)

// CleanDisplayName removes decoration added by upstream feed lists: latency
// prefixes ("101msapple Foo"), generic prefixes ("影视 Foo"), trailing status
// words ("Foo 采集", "Foo API慢", "Foo 1080P中", "Foo - NSFW") and the counter in
// parenthesised hosts ("Foo (host 2)" -> "Foo (host)"). The original label is
// kept when it carries no noise so curated names are never damaged.
func CleanDisplayName(name, api string) string {
	name = strings.TrimSpace(reSpaces.ReplaceAllString(name, " "))
	if name == "" {
		return HostLabel(api)
	}
	name = reTrailingIndex.ReplaceAllString(name, " ($1)")
	for i := 0; i < 4; i++ {
		prev := name
		name = reLatencyPrefix.ReplaceAllString(name, "")
		name = reGenericPrefix.ReplaceAllString(name, "")
		name = reTrailingNoise.ReplaceAllString(name, "")
		name = reHuangSuffix.ReplaceAllString(name, "$1")
		name = strings.TrimSpace(strings.Trim(name, "-_| "))
		if name == prev {
			break
		}
	}
	name = strings.TrimSpace(reSpaces.ReplaceAllString(name, " "))
	if name == "" {
		return HostLabel(api)
	}
	return name
}

// HostLabel returns the bare host of an API URL, without "www." and with a
// non-default port kept, suitable for disambiguating duplicate source names.
func HostLabel(api string) string {
	u, err := url.Parse(strings.TrimSpace(api))
	if err != nil || u.Host == "" {
		return strings.TrimSpace(api)
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if host == "" {
		return strings.TrimSpace(api)
	}
	if port := u.Port(); port != "" {
		return host + ":" + port
	}
	return host
}
