package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/looomix/tvbox-configs/internal/gen"
	"github.com/looomix/tvbox-configs/internal/model"
)

const testLiveURL = "https://live.hacks.tools/tv/iptv4.txt"

// testReport covers a verified general source, a lite-eligible source, an
// unverified source, a 18+ source and an adult source, plus one live playlist.
func testReport(stamp string) *model.Report {
	return &model.Report{
		UpdatedAt:         stamp,
		Total:             5,
		Alive:             4,
		Unverified:        1,
		Mode:              "full",
		DeepCheckedAt:     stamp,
		DeepIntervalHours: 360,
		Sources: []model.Status{
			{ID: "jia", Name: "甲站", API: "https://a.example.com/api.php/provide/vod", Group: "动漫", Enabled: true, State: "ok", LatencyMs: 88, Vods: 20, Searchable: true, SuccessRate: 1, Score: 92.8, Priority: 1},
			{ID: "yi", Name: "乙站", API: "https://b.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "limited", LatencyMs: 0},
			{ID: "bing", Name: "丙站", API: "https://c.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "ok", LatencyMs: 60, Vods: 15, Searchable: true, SuccessRate: 0.95, Score: 98.9, Priority: 2},
			{ID: "ding", Name: "丁站", API: "https://d.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok", LatencyMs: 45, Vods: 30, Searchable: true, SuccessRate: 1, Score: 99.9, Priority: 3},
			{ID: "wu", Name: "戊站", API: "https://e.example.com/api.php/provide/vod", Group: "18+", Enabled: true, State: "ok", LatencyMs: 70, Vods: 12, Searchable: true, SuccessRate: 0.9, Score: 91.5, Priority: 4},
		},
	}
}

func testLives() []model.Live {
	return []model.Live{{Key: "iptv4", Name: "IPTV4 直播源", URL: testLiveURL, Enabled: true}}
}

func TestWriteAllArtifactsFilesStayInSync(t *testing.T) {
	dir := t.TempDir()
	stamp := "2026-11-30T09:00:00Z"
	if err := writeAllArtifacts(dir, "looomix", "TVbox-Configs", "main", testReport(stamp), testLives()); err != nil {
		t.Fatal(err)
	}
	readAt := func(base, name string) string {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(base, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	read := func(name string) string { return readAt(dir, name) }

	firstIndex := read("index.json")
	var idx model.Index
	if err := json.Unmarshal([]byte(firstIndex), &idx); err != nil {
		t.Fatal(err)
	}
	if idx.UpdatedAt != stamp {
		t.Fatalf("index updated_at = %q, want %q", idx.UpdatedAt, stamp)
	}
	if len(idx.Urls) != 5 {
		t.Fatalf("index urls = %d, want 5 routes", len(idx.Urls))
	}
	if !strings.Contains(firstIndex, "jsdelivr") || strings.Contains(firstIndex, "github.io") {
		t.Fatalf("index routes should include jsDelivr and never github.io: %s", firstIndex)
	}
	var mf model.MirrorFile
	if err := json.Unmarshal([]byte(read("mirror.json")), &mf); err != nil {
		t.Fatal(err)
	}
	if len(mf.Files) == 0 || len(mf.Files[0].Mirrors) != len(idx.Urls) {
		t.Fatalf("mirror routes and index urls disagree")
	}
	for i, m := range mf.Files[0].Mirrors {
		if idx.Urls[i].Name != m.Name || idx.Urls[i].URL != m.URL {
			t.Fatalf("route %d mismatch: %+v vs %+v", i, idx.Urls[i], m)
		}
	}
	firstTXT := read("tvbox.txt")
	if !strings.Contains(firstTXT, "# Updated 2026-11-30 09:00:00 UTC") {
		t.Fatalf("tvbox.txt missing publish stamp: %q", firstTXT)
	}
	if lines := strings.Count(firstTXT, "\n"); lines != 7 {
		t.Fatalf("tvbox.txt lines = %d, want 7 (2 comments + 5 routes)", lines)
	}
	for _, m := range mf.Files[0].Mirrors {
		if !strings.Contains(firstTXT, m.Name+","+m.URL) {
			t.Fatalf("tvbox.txt missing route %s", m.Name)
		}
	}

	// Only verified general sources may reach the general artifacts.
	tvbox := read("tvbox.json")
	if strings.Contains(tvbox, "b.example.com") || strings.Contains(tvbox, "c.example.com") || strings.Contains(tvbox, "e.example.com") || !strings.Contains(tvbox, "a.example.com") || !strings.Contains(tvbox, "d.example.com") {
		t.Fatalf("tvbox.json published the wrong set: %s", tvbox)
	}
	// Live source must be present in every config family.
	if !strings.Contains(tvbox, testLiveURL) {
		t.Fatalf("tvbox.json missing live source: %s", tvbox)
	}
	for _, f := range []string{"moontv.json", "libretv.json", "list.json", "sources.txt", "mirror.json"} {
		if !strings.Contains(read(f), testLiveURL) && f != "list.json" {
			t.Fatalf("%s missing live source", f)
		}
	}
	for _, gone := range []string{"echotv.json", "kvideo.json", "ouonnkitv.json"} {
		if _, err := os.Stat(filepath.Join(dir, gone)); !os.IsNotExist(err) {
			t.Fatalf("obsolete alias file %s should not be generated", gone)
		}
	}
	if strings.Contains(read("sources.txt"), "b.example.com") {
		t.Fatalf("sources.txt published an unverified source")
	}
	// Base58 subscription must exist and decode back to moontv config text.
	b58 := read(filepath.Join("base58", "moontv.txt"))
	if b58 == "" || strings.Contains(b58, "api") {
		t.Fatalf("base58 subscription looks wrong: %q", b58[:min(len(b58), 40)])
	}

	// Lite bucket holds only searchable, high-success-rate sources.
	liteTV := readAt(filepath.Join(dir, "lite"), "tvbox.json")
	if !strings.Contains(liteTV, "a.example.com") || !strings.Contains(liteTV, "d.example.com") || strings.Contains(liteTV, "b.example.com") || strings.Contains(liteTV, "c.example.com") || strings.Contains(liteTV, "e.example.com") {
		t.Fatalf("lite tvbox.json wrong set: %s", liteTV)
	}

	// Category configs for non-adult groups.
	var catIdx model.CategoryIndex
	if err := json.Unmarshal([]byte(readAt(filepath.Join(dir, "categories"), "index.json")), &catIdx); err != nil {
		t.Fatal(err)
	}
	if len(catIdx.Categories) < 2 {
		t.Fatalf("category index = %+v", catIdx)
	}
	anime := readAt(filepath.Join(dir, "categories"), "anime.json")
	if !strings.Contains(anime, "a.example.com") || !strings.Contains(anime, testLiveURL) {
		t.Fatalf("anime category config missing site or live: %s", anime)
	}

	adultDir := filepath.Join(dir, "adult")
	adultTVBox := readAt(adultDir, "tvbox.json")
	if !strings.Contains(adultTVBox, "c.example.com") || strings.Contains(adultTVBox, "a.example.com") || strings.Contains(adultTVBox, "b.example.com") || strings.Contains(adultTVBox, "e.example.com") || !strings.Contains(adultTVBox, testLiveURL) {
		t.Fatalf("adult tvbox.json published the wrong set: %s", adultTVBox)
	}
	adultMirror := readAt(adultDir, "mirror.json")
	if !strings.Contains(adultMirror, "api/adult/tvbox.json") || strings.Contains(adultMirror, "github.io") {
		t.Fatalf("adult mirror.json has wrong links: %s", adultMirror)
	}
	adultLite := readAt(filepath.Join(adultDir, "lite"), "tvbox.json")
	if !strings.Contains(adultLite, "c.example.com") || strings.Contains(adultLite, "a.example.com") || strings.Contains(adultLite, "e.example.com") {
		t.Fatalf("adult lite tvbox.json wrong set: %s", adultLite)
	}

	// 18+ bucket is separate from both general and adult.
	r18Dir := filepath.Join(dir, "18plus")
	r18TVBox := readAt(r18Dir, "tvbox.json")
	if !strings.Contains(r18TVBox, "e.example.com") || strings.Contains(r18TVBox, "a.example.com") || strings.Contains(r18TVBox, "c.example.com") || !strings.Contains(r18TVBox, testLiveURL) {
		t.Fatalf("18+ tvbox.json published the wrong set: %s", r18TVBox)
	}
	r18Mirror := readAt(r18Dir, "mirror.json")
	if !strings.Contains(r18Mirror, "api/18plus/tvbox.json") || strings.Contains(r18Mirror, "github.io") {
		t.Fatalf("18+ mirror.json has wrong links: %s", r18Mirror)
	}
	r18Lite := readAt(filepath.Join(r18Dir, "lite"), "tvbox.json")
	if !strings.Contains(r18Lite, "e.example.com") || strings.Contains(r18Lite, "a.example.com") || strings.Contains(r18Lite, "c.example.com") {
		t.Fatalf("18+ lite tvbox.json wrong set: %s", r18Lite)
	}
	if strings.Contains(readAt(filepath.Join(dir, "categories"), "anime.json"), "e.example.com") {
		t.Fatalf("18+ source leaked into category config")
	}

	var healthy model.Healthy
	if err := json.Unmarshal([]byte(read("healthy.json")), &healthy); err != nil {
		t.Fatal(err)
	}
	if healthy.Total != 2 || len(healthy.Sites) != 2 {
		t.Fatalf("healthy.json total=%d sites=%d, want 2/2", healthy.Total, len(healthy.Sites))
	}
	found := false
	for _, s := range healthy.Sites {
		if s.API == "https://a.example.com/api.php/provide/vod" {
			found = true
			if s.LatencyMs != 88 || s.Group != "动漫" || s.Score == 0 {
				t.Fatalf("healthy.json lost probe data: %+v", s)
			}
		}
	}
	if !found {
		t.Fatalf("healthy.json missing verified source: %+v", healthy.Sites)
	}

	// A later publish must refresh every entry file coherently.
	next := "2026-12-01T09:00:00Z"
	if err := writeAllArtifacts(dir, "looomix", "TVbox-Configs", "main", testReport(next), testLives()); err != nil {
		t.Fatal(err)
	}
	if second := read("index.json"); second == firstIndex || !strings.Contains(second, next) {
		t.Fatalf("index.json did not refresh")
	}
	if second := read("tvbox.txt"); !strings.Contains(second, "2026-12-01 09:00:00 UTC") || second == firstTXT {
		t.Fatalf("tvbox.txt did not refresh")
	}
}

func TestStreakOf(t *testing.T) {
	cases := []struct {
		name string
		hist []model.Check
		want int
	}{
		{"empty", nil, 0},
		{"last ok", []model.Check{{OK: false}, {OK: true}}, 0},
		{"three fails", []model.Check{{OK: true}, {OK: false}, {OK: false}, {OK: false}}, 3},
		{"all fails", []model.Check{{OK: false}, {OK: false}}, 2},
	}
	for _, c := range cases {
		if got := streakOf(c.hist); got != c.want {
			t.Fatalf("%s: streakOf = %d, want %d", c.name, got, c.want)
		}
	}
}

func TestScoreAndPriorities(t *testing.T) {
	hist := []model.Check{{OK: true}, {OK: true}, {OK: false}, {OK: true}}
	rate, score, _ := scoreBreakdownOf(hist, 500, true, 10, true)
	if rate != 0.75 {
		t.Fatalf("rate = %v, want 0.75", rate)
	}
	if score <= 0 || score > 80 {
		t.Fatalf("unexpected score %v", score)
	}
	list := []model.Status{
		{Name: "a", Enabled: true, Score: 50, LatencyMs: 100},
		{Name: "b", Enabled: true, Score: 90, LatencyMs: 300},
		{Name: "off", Enabled: false, Score: 99},
		{Name: "blk", Enabled: true, Blacklisted: true, Score: 99},
	}
	assignPriorities(list)
	if list[0].Priority != 2 || list[1].Priority != 1 || list[2].Priority != 0 || list[3].Priority != 0 {
		t.Fatalf("priorities = %+v", list)
	}
}

func TestApplyFeedGroup(t *testing.T) {
	items := []model.Source{{Name: "s1", Group: "综合"}, {Name: "s2", Group: "成人"}}
	applyFeedGroup(items, "18+")
	if items[0].Group != "18+" || items[1].Group != "18+" {
		t.Fatalf("18+ feed group not applied: %+v", items)
	}
	applyFeedGroup(items, "动漫")
	if items[0].Group != "18+" {
		t.Fatalf("non-restricted feed hint must be ignored: %+v", items)
	}
	applyFeedGroup(items, "成人")
	if items[0].Group != "成人" {
		t.Fatalf("adult feed group not applied: %+v", items)
	}
}

func TestApplyOverrides(t *testing.T) {
	before := []model.Source{{Name: "raw", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true}}
	list := append([]model.Source(nil), before...)
	off := false
	applyOverrides(before, list, []model.SourcePatch{{API: "https://a.example.com/api.php/provide/vod", Name: "新名字", Group: "动漫", Enabled: &off}})
	if list[0].Name != "新名字" || list[0].Group != "动漫" || list[0].Enabled {
		t.Fatalf("override not applied: %+v", list[0])
	}
}

func TestLoadLivesDefault(t *testing.T) {
	lives := loadLives(filepath.Join(t.TempDir(), "missing.json"))
	if len(lives) != 1 || lives[0].URL != testLiveURL || !lives[0].Enabled {
		t.Fatalf("default live fallback wrong: %+v", lives)
	}
	if gen.Base58Encode([]byte("hello world")) != "StV1DL6CwTryKyV" {
		t.Fatalf("base58 vector mismatch: %s", gen.Base58Encode([]byte("hello world")))
	}
}
