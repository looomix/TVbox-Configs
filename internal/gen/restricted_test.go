package gen

import (
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

// adultReport mixes one publishable source with two restricted ones, one of
// which is the only entry that would otherwise be verified and enabled.
func adultReport() *model.Report {
	return &model.Report{Sources: []model.Status{
		{Name: "甲站", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok"},
		{Name: "乙站", API: "https://b.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "ok"},
		{Name: "丙站", API: "https://c.example.com/api.php/provide/vod", Group: " 成人 ", Enabled: true, State: "ok"},
		{Name: "丁站", API: "https://d.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "down"},
	}}
}

func TestSitesOfHoldsRestrictedGroups(t *testing.T) {
	IncludeAdult = false
	t.Cleanup(func() { IncludeAdult = false })

	sites := SitesOf(adultReport())
	if len(sites) != 1 {
		t.Fatalf("published %d sites, want 1: %+v", len(sites), sites)
	}
	if sites[0].Group != "综合" || sites[0].API != "https://a.example.com/api.php/provide/vod" {
		t.Fatalf("wrong survivor: %+v", sites[0])
	}
}

func TestSitesOfIncludesRestrictedGroupsWhenOptedIn(t *testing.T) {
	IncludeAdult = true
	t.Cleanup(func() { IncludeAdult = false })

	// The dead 成人 entry still stays out: only verified sources publish.
	sites := SitesOf(adultReport())
	if len(sites) != 3 {
		t.Fatalf("published %d sites, want 3: %+v", len(sites), sites)
	}
}

func TestRestrictedNormalizesWhitespace(t *testing.T) {
	IncludeAdult = false
	cases := map[string]bool{"成人": true, " 成人 ": true, "综合": false, "": false, "NSFW": false}
	for group, want := range cases {
		if got := Restricted(group); got != want {
			t.Fatalf("Restricted(%q) = %v, want %v", group, got, want)
		}
	}
}
