package gen

import (
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

func TestNormalizeAPI(t *testing.T) {
	cases := []struct{ raw, want string }{
		{"https://www.360zy.com/api.php/provide/vod", "360zy.com/provide/vod"},
		{"https://360zy.com/api.php/provide/vod/at/xml", "360zy.com/provide/vod"},
		{"https://360zy.com/API.php/provide/vod/", "360zy.com/provide/vod"},
		{"http://360zy.com:8080/api.php/provide/vod?ac=detail", "360zy.com/provide/vod"},
		{"https://360zy.com/api.php/vod2", "360zy.com/vod2"},
		{"https://360zy.com/inc/api.php", "360zy.com/inc"},
		{"https://360zy.com/", "360zy.com"},
		{"https://proxy.example.com/api?url=https://a.com/api.php/provide/vod", "proxy.example.com|a.com/provide/vod"},
		{"", ""},
	}
	for _, c := range cases {
		if got := NormalizeAPI(c.raw); got != c.want {
			t.Errorf("NormalizeAPI(%q) = %q, want %q", c.raw, got, c.want)
		}
	}
}

func TestDedupeKeepsSameNameDifferentEndpoints(t *testing.T) {
	in := []model.Source{
		{Name: "无尽资源", API: "https://a.example.com/api.php/provide/vod"},
		{Name: "无尽资源", API: "https://b.example.com/api.php/provide/vod"},
		{Name: "无尽资源", API: "https://a.example.com/api.php/provide/vod/at/xml"},
	}
	out, removed := Dedupe(in)
	if len(out) != 2 || removed != 1 {
		t.Fatalf("kept %d removed %d, want 2/1", len(out), removed)
	}
	if out[0].Name == out[1].Name {
		t.Errorf("display names must stay unique, got %q twice", out[0].Name)
	}
}

// Every group label feed.GroupFor can emit must survive publish. When the two
// vocabularies drifted apart, 成人 / 少儿 / 体育 / 资讯 were all rewritten to
// 综合 and the group filter could no longer find them.
func TestGroupOfKeepsEveryFeedGroup(t *testing.T) {
	for _, g := range []string{"综合", "影视", "动漫", "综艺", "短剧", "成人", "少儿", "体育", "资讯", "其他"} {
		if got := groupOf(g); got != g {
			t.Fatalf("groupOf(%q) = %q, want it kept", g, got)
		}
	}
	if got := groupOf("未知分类"); got != "综合" {
		t.Fatalf("unknown group = %q, want 综合", got)
	}
}

// Duplicate endpoints keep their alternate URL as an alias for failover.
func TestDedupeKeepsAliases(t *testing.T) {
	in := []model.Source{
		{Name: "甲", API: "https://a.example.com/api.php/provide/vod?ac=detail"},
		{Name: "甲2", API: "https://a.example.com/api.php/provide/vod?ac=videolist"},
		{Name: "甲3", API: "https://a.example.com/api.php/provide/vod/at/xml"},
	}
	out, removed := Dedupe(in)
	if len(out) != 1 || removed != 2 {
		t.Fatalf("kept %d removed %d, want 1/2", len(out), removed)
	}
	if len(out[0].Aliases) != 2 {
		t.Fatalf("aliases = %v, want 2 alternates", out[0].Aliases)
	}
}
