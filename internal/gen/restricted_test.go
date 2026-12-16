package gen

import (
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

// adultReport mixes one general source with adult ones, including one dead
// entry and one group label padded with spaces.
func adultReport() *model.Report {
	return &model.Report{Sources: []model.Status{
		{Name: "甲站", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok"},
		{Name: "乙站", API: "https://b.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "ok"},
		{Name: "丙站", API: "https://c.example.com/api.php/provide/vod", Group: " 成人 ", Enabled: true, State: "ok"},
		{Name: "丁站", API: "https://d.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "down"},
	}}
}

func TestSitesOfSplitsAdultIntoOwnBucket(t *testing.T) {
	general := SitesOf(adultReport())
	if len(general) != 1 || general[0].Group != "综合" {
		t.Fatalf("general sites = %+v, want only 综合", general)
	}
	adult := AdultSitesOf(adultReport())
	if len(adult) != 2 {
		t.Fatalf("adult sites = %d, want 2: %+v", len(adult), adult)
	}
	for _, s := range adult {
		if s.Group != "成人" {
			t.Fatalf("adult site has wrong group: %+v", s)
		}
	}
}

func TestIsAdultGroupNormalizesWhitespace(t *testing.T) {
	cases := map[string]bool{"成人": true, " 成人 ": true, "综合": false, "": false, "NSFW": false}
	for group, want := range cases {
		if got := IsAdultGroup(group); got != want {
			t.Fatalf("IsAdultGroup(%q) = %v, want %v", group, got, want)
		}
	}
}
