package gen

import (
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

// restrictedReport mixes general sources with 18+ and adult ones, including
// dead entries and group labels padded with spaces.
func restrictedReport() *model.Report {
	return &model.Report{Sources: []model.Status{
		{Name: "甲站", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok"},
		{Name: "乙站", API: "https://b.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "ok"},
		{Name: "丙站", API: "https://c.example.com/api.php/provide/vod", Group: " 成人 ", Enabled: true, State: "ok"},
		{Name: "丁站", API: "https://d.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "down"},
		{Name: "戊站", API: "https://e.example.com/api.php/provide/vod", Group: "18+", Enabled: true, State: "ok"},
		{Name: "己站", API: "https://f.example.com/api.php/provide/vod", Group: " 18+ ", Enabled: true, State: "ok"},
		{Name: "庚站", API: "https://g.example.com/api.php/provide/vod", Group: "18+", Enabled: true, State: "limited"},
	}}
}

func TestSitesOfSplitsRestrictedIntoOwnBuckets(t *testing.T) {
	general := SitesOf(restrictedReport())
	if len(general) != 1 || general[0].Group != "综合" {
		t.Fatalf("general sites = %+v, want only 综合", general)
	}
	adult := AdultSitesOf(restrictedReport())
	if len(adult) != 2 {
		t.Fatalf("adult sites = %d, want 2: %+v", len(adult), adult)
	}
	for _, s := range adult {
		if s.Group != "成人" {
			t.Fatalf("adult site has wrong group: %+v", s)
		}
	}
	r18 := R18SitesOf(restrictedReport())
	if len(r18) != 2 {
		t.Fatalf("18+ sites = %d, want 2: %+v", len(r18), r18)
	}
	for _, s := range r18 {
		if s.Group != "18+" {
			t.Fatalf("18+ site has wrong group: %+v", s)
		}
	}
}

func TestLiteSitesOfSeparatesBuckets(t *testing.T) {
	rep := &model.Report{Sources: []model.Status{
		{Name: "a", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok", Searchable: true, SuccessRate: 1},
		{Name: "b", API: "https://b.example.com/api.php/provide/vod", Group: "18+", Enabled: true, State: "ok", Searchable: true, SuccessRate: 1},
		{Name: "c", API: "https://c.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "ok", Searchable: true, SuccessRate: 1},
	}}
	if got := LiteSitesOf(rep, BucketGeneral); len(got) != 1 || got[0].API != "https://a.example.com/api.php/provide/vod" {
		t.Fatalf("general lite = %+v", got)
	}
	if got := LiteSitesOf(rep, BucketR18); len(got) != 1 || got[0].Group != "18+" {
		t.Fatalf("18+ lite = %+v", got)
	}
	if got := LiteSitesOf(rep, BucketAdult); len(got) != 1 || got[0].Group != "成人" {
		t.Fatalf("adult lite = %+v", got)
	}
}

func TestIsAdultGroupNormalizesWhitespace(t *testing.T) {
	cases := map[string]bool{"成人": true, " 成人 ": true, "18+": false, "综合": false, "": false, "NSFW": false}
	for group, want := range cases {
		if got := model.IsAdultGroup(group); got != want {
			t.Fatalf("IsAdultGroup(%q) = %v, want %v", group, got, want)
		}
	}
}

func TestIsR18GroupNormalizesWhitespace(t *testing.T) {
	cases := map[string]bool{"18+": true, " 18+ ": true, "成人": false, "综合": false, "": false}
	for group, want := range cases {
		if got := model.IsR18Group(group); got != want {
			t.Fatalf("IsR18Group(%q) = %v, want %v", group, got, want)
		}
	}
	if !IsRestrictedGroup("18+") || !IsRestrictedGroup("成人") || IsRestrictedGroup("综合") {
		t.Fatalf("IsRestrictedGroup classification is wrong")
	}
}
