package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/looomix/tvbox-configs/internal/model"
)

// testReport is a one-source report; writeArtifacts only needs the fields it
// renders, so this keeps the test independent of the probe.
func testReport(stamp string) *model.Report {
	return &model.Report{
		UpdatedAt:  stamp,
		Total:      2,
		Alive:      1,
		Unverified: 1,
		Sources: []model.Status{
			{Name: "甲站", API: "https://a.example.com/api.php/provide/vod", Group: "动漫", Enabled: true, State: "ok", LatencyMs: 88, Vods: 20, Searchable: true},
			{Name: "乙站", API: "https://b.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "limited", LatencyMs: 0},
			{Name: "丙站", API: "https://c.example.com/api.php/provide/vod", Group: "成人", Enabled: true, State: "ok", LatencyMs: 60, Vods: 15, Searchable: true},
		},
	}
}

func TestWriteArtifactsFilesStayInSync(t *testing.T) {
	dir := t.TempDir()
	stamp := "2026-11-30T09:00:00Z"
	if err := writeArtifacts(dir, "looomix", "TVbox-Configs", "main", testReport(stamp), false); err != nil {
		t.Fatal(err)
	}
	adultDir := filepath.Join(dir, "adult")
	if err := writeArtifacts(adultDir, "looomix", "TVbox-Configs", "main", testReport(stamp), true); err != nil {
		t.Fatal(err)
	}
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	firstIndex := read("index.json")
	var idx model.Index
	if err := json.Unmarshal([]byte(firstIndex), &idx); err != nil {
		t.Fatal(err)
	}
	if idx.UpdatedAt != stamp {
		t.Fatalf("index updated_at = %q, want %q", idx.UpdatedAt, stamp)
	}
	if len(idx.Urls) != 4 {
		t.Fatalf("index urls = %d, want 4", len(idx.Urls))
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
	if !strings.Contains(firstTXT, "# 更新于 2026-11-30 09:00:00 UTC") {
		t.Fatalf("tvbox.txt missing publish stamp: %q", firstTXT)
	}
	if lines := strings.Count(firstTXT, "\n"); lines != 6 {
		t.Fatalf("tvbox.txt lines = %d, want 6 (2 comments + 4 routes)", lines)
	}
	for _, m := range mf.Files[0].Mirrors {
		if !strings.Contains(firstTXT, m.Name+","+m.URL) {
			t.Fatalf("tvbox.txt missing route %s", m.Name)
		}
	}

	// Only the verified source may reach any published artifact.
	tvbox := read("tvbox.json")
	if strings.Contains(tvbox, "b.example.com") || strings.Contains(tvbox, "c.example.com") || !strings.Contains(tvbox, "a.example.com") {
		t.Fatalf("tvbox.json published the wrong set: %s", tvbox)
	}
	if strings.Contains(read("sources.txt"), "b.example.com") {
		t.Fatalf("sources.txt published an unverified source")
	}
	// Adult sources live in the separate adult directory with their own links.
	adultTVBox, err := os.ReadFile(filepath.Join(adultDir, "tvbox.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(adultTVBox), "c.example.com") || strings.Contains(string(adultTVBox), "a.example.com") || strings.Contains(string(adultTVBox), "b.example.com") {
		t.Fatalf("adult tvbox.json published the wrong set: %s", adultTVBox)
	}
	adultMirror, err := os.ReadFile(filepath.Join(adultDir, "mirror.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(adultMirror), "api/adult/tvbox.json") || strings.Contains(string(adultMirror), "github.io") {
		t.Fatalf("adult mirror.json has wrong links: %s", adultMirror)
	}
	var healthy model.Healthy
	if err := json.Unmarshal([]byte(read("healthy.json")), &healthy); err != nil {
		t.Fatal(err)
	}
	if healthy.Total != 1 || len(healthy.Sites) != 1 {
		t.Fatalf("healthy.json total=%d sites=%d, want 1/1", healthy.Total, len(healthy.Sites))
	}
	if healthy.Sites[0].API != "https://a.example.com/api.php/provide/vod" || healthy.Sites[0].LatencyMs != 88 {
		t.Fatalf("healthy.json lost the probe data: %+v", healthy.Sites[0])
	}
	if healthy.Sites[0].Group != "动漫" {
		t.Fatalf("healthy.json group = %q, want 动漫", healthy.Sites[0].Group)
	}

	// A later publish must change both entry files, so git shows one coherent
	// refresh across every artifact instead of stale timestamps.
	next := "2026-12-01T09:00:00Z"
	if err := writeArtifacts(dir, "looomix", "TVbox-Configs", "main", testReport(next), false); err != nil {
		t.Fatal(err)
	}
	if err := writeArtifacts(adultDir, "looomix", "TVbox-Configs", "main", testReport(next), true); err != nil {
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
