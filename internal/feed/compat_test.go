package feed

import (
	"encoding/base64"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestNormalizeFeedURL(t *testing.T) {
	cases := map[string]string{
		"https://github.com/puppet680/cms-config/blob/main/full_status.json": "https://raw.githubusercontent.com/puppet680/cms-config/main/full_status.json",
		"https://github.com/loonature/box/raw/main/20260610.json":            "https://raw.githubusercontent.com/loonature/box/main/20260610.json",
		"https://raw.githubusercontent.com/a/b/main/x.json":                  "https://raw.githubusercontent.com/a/b/main/x.json",
		"https://github.com/a/b/tree/main":                                   "https://github.com/a/b/tree/main",
	}
	for in, want := range cases {
		if got := normalizeFeedURL(in); got != want {
			t.Errorf("normalizeFeedURL(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseCommaList(t *testing.T) {
	body := "# comment\n测试站,https://example.com/api.php/provide/vod\n另一站|https://other.com/api.php/provide/vod\n"
	got := Parse([]byte(body))
	if len(got) != 2 {
		t.Fatalf("Parse comma list = %d sources, want 2: %+v", len(got), got)
	}
	if got[0].Name != "测试站" || got[0].API != "https://example.com/api.php/provide/vod" {
		t.Fatalf("first source = %+v", got[0])
	}
}

func TestParsePipeWithExtraColumns(t *testing.T) {
	body := "360资源站|https://360zy.com/api.php/provide/vod/|json|99.999%\n"
	got := Parse([]byte(body))
	if len(got) != 1 {
		t.Fatalf("Parse pipe list = %d sources, want 1: %+v", len(got), got)
	}
	if got[0].Name != "360" || got[0].API != "https://360zy.com/api.php/provide/vod" {
		t.Fatalf("source = %+v", got[0])
	}
}

// 🔞 is stripped from display names, so classification must happen on the raw
// upstream label; NSFW categories must also survive a generic display name.
func TestParseAdultMarkersBeforeCleaning(t *testing.T) {
	got := Parse([]byte(`[{"name":"🔞155-资源","url":"https://a.example.com/api.php/provide/vod","category":"General"}]`))
	if len(got) != 1 || got[0].Group != "成人" || got[0].Name != "155-" {
		t.Fatalf("adult icon parse = %+v", got)
	}
	got = Parse([]byte(`[{"name":"普通站","url":"https://b.example.com/api.php/provide/vod","category":"NSFW"}]`))
	if len(got) != 1 || got[0].Group != "成人" {
		t.Fatalf("NSFW category parse = %+v", got)
	}
	got = Parse([]byte(`{"api_site":{"kxgav":{"name":"普通站","api":"https://c.example.com/api.php/provide/vod"}}}`))
	if len(got) != 1 || got[0].Group != "成人" {
		t.Fatalf("adult map key parse = %+v", got)
	}
}

func TestParseStringBooleanDisabled(t *testing.T) {
	body := `[{"name":"one","url":"https://a.com/api.php/provide/vod","isEnabled":"false"},{"name":"two","url":"https://b.com/api.php/provide/vod","enabled":1}]`
	got := Parse([]byte(body))
	if len(got) != 1 || got[0].Name != "two" {
		t.Fatalf("string boolean parse = %+v, want only 'two'", got)
	}
}

func TestGroupFor(t *testing.T) {
	cases := map[string]string{
		"麻豆 - NSFW": "成人",
		"AIvin":     "成人",
		"动漫花园":      "动漫",
		"体育直播":      "体育",
		"普通影视":      "综合",
		"🔞155-资源":   "成人",
		"🔞-老色逼-":    "成人",
		"某站 - NSFW": "成人",
		"18+ 福利专区":  "18+",
		"深夜伦理":      "18+",
		"18禁写真":     "18+",
	}
	for name, want := range cases {
		if got := GroupFor(name); got != want {
			t.Errorf("GroupFor(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestParseAdultFlagAndR18Marker(t *testing.T) {
	got := Parse([]byte(`{"sources":[
		{"name":"普通名","url":"https://a.example.com/api.php/provide/vod","isAdult":true},
		{"name":"18+ 专区","type":1,"api":"https://b.example.com/api.php/provide/vod"}
	]}`))
	if len(got) != 2 {
		t.Fatalf("parse adult flag = %+v", got)
	}
	if got[0].Group != "成人" {
		t.Fatalf("isAdult flag group = %q, want 成人", got[0].Group)
	}
	if got[1].Group != "18+" {
		t.Fatalf("18+ label group = %q, want 18+", got[1].Group)
	}
}

// Hand-edited TVBox configs often include // section comments and trailing
// commas; the parser should still extract their CMS sites.
func TestParseLenientJSONConfig(t *testing.T) {
	body := `{
		// 主线路
		"sites": [
			{"key":"a","name":"甲站","type":1,"api":"https://a.example.com/api.php/provide/vod",},
			{"key":"b","name":"爬虫站","type":3,"api":"csp_Spider"},
		],
	}`
	got := Parse([]byte(body))
	if len(got) != 1 || got[0].Name != "甲站" || got[0].API != "https://a.example.com/api.php/provide/vod" {
		t.Fatalf("lenient json parse = %+v", got)
	}
}

// A TVBox config mixes CMS sites with Spider (type 3) and remote API (type 4)
// sites. The latter two need a jar/plugin and can never pass a CMS probe, so
// they are dropped instead of being imported as permanently dead rows.
func TestParseSkipsPluginSites(t *testing.T) {
	data := []byte(`{"sites":[
		{"key":"cms","name":"CMS 站","type":1,"api":"https://a.example.com/api.php/provide/vod"},
		{"key":"xml","name":"XML 站","api":"https://b.example.com/api.php/provide/vod/at/xml"},
		{"key":"spider","name":"爬虫站","type":3,"api":"csp_Spider","ext":"https://x.example.com/spider.jar"},
		{"key":"jar","name":"jar 站","api":"https://c.example.com/api.php/provide/vod","ext":"https://x.example.com/a.jar"},
		{"key":"remote","name":"远程 API","type":4,"api":"https://d.example.com/api.php/provide/vod"}
	]}`)
	got := Parse(data)
	names := make([]string, 0, len(got))
	for _, s := range got {
		names = append(names, s.Name)
	}
	if len(got) != 2 || names[0] != "CMS 站" || names[1] != "XML 站" {
		t.Fatalf("want only the two CMS entries, got %v", names)
	}
}

func TestParseBase64WrappedJSON(t *testing.T) {
	raw := `[{"name":"编码站","url":"https://b64.example.com/api.php/provide/vod"}]`
	body := base64.StdEncoding.EncodeToString([]byte(raw))
	got := Parse([]byte(body))
	if len(got) != 1 || got[0].Name != "编码站" || got[0].API != "https://b64.example.com/api.php/provide/vod" {
		t.Fatalf("base64 parse = %+v", got)
	}
}

func TestUsableURLRejectsNonHTTP(t *testing.T) {
	for _, raw := range []string{"", "httpfoo", "ftp://example.com/a", "javascript:alert(1)", "http://", "https:///path", "http://127.0.0.1:10079/proxy", "http://localhost/a"} {
		if usableURL(raw) {
			t.Fatalf("usableURL(%q) should be false", raw)
		}
	}
	for _, raw := range []string{"http://example.com/api.php/provide/vod", "https://example.com:8443/a"} {
		if !usableURL(raw) {
			t.Fatalf("usableURL(%q) should be true", raw)
		}
	}
}

func TestFeedCandidatesHandlesRefsHeads(t *testing.T) {
	raw := "https://raw.githubusercontent.com/owner/repo/refs/heads/main/path/list.json"
	want := []string{
		raw,
		"https://gh-proxy.com/" + raw,
		"https://gcore.jsdelivr.net/gh/owner/repo@main/path/list.json",
	}
	if got := feedCandidates(raw); !reflect.DeepEqual(got, want) {
		t.Fatalf("feedCandidates(refs/heads) = %v, want %v", got, want)
	}
}

func TestRepairJSONKeepsCommasInsideStrings(t *testing.T) {
	in := `[{"name":"a,}","url":"https://a.example.com/api.php/provide/vod",},]`
	repaired := string(repairJSON([]byte(in)))
	if !strings.Contains(repaired, `"a,}"`) {
		t.Fatalf("trailing-comma repair corrupted string: %s", repaired)
	}
	var v any
	if err := json.Unmarshal([]byte(repaired), &v); err != nil {
		t.Fatalf("repaired JSON invalid: %v (%s)", err, repaired)
	}
}
