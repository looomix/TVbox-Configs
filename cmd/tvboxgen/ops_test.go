package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/looomix/tvbox-configs/internal/gen"
	"github.com/looomix/tvbox-configs/internal/model"
	"github.com/looomix/tvbox-configs/internal/probe"
)

func TestAppendCheckStateLimitedBreaksDownStreak(t *testing.T) {
	now := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	hist := gen.AppendCheckState(nil, "down", 0, now, 30)
	hist = gen.AppendCheckState(hist, "down", 0, now.Add(time.Hour), 30)
	if hist[len(hist)-1].OK || hist[len(hist)-1].Limited {
		t.Fatalf("down check must be neither ok nor limited: %+v", hist)
	}
	hist = gen.AppendCheckState(hist, "limited", 0, now.Add(2*time.Hour), 30)
	last := hist[len(hist)-1]
	if last.OK || !last.Limited {
		t.Fatalf("limited check flags wrong: %+v", last)
	}
	if streak := streakOf(hist); streak != 0 {
		t.Fatalf("limited observation must interrupt a failure run, got streak %d", streak)
	}
	hist = gen.AppendCheckState(hist, "ok", 42, now.Add(3*time.Hour), 30)
	if streak := streakOf(hist); streak != 0 {
		t.Fatalf("ok must reset the streak, got %d", streak)
	}
}

func TestScoreBreakdownParts(t *testing.T) {
	_, score, parts := scoreBreakdownOf(nil, 100, true, 50, true)
	if score != 0 || parts != nil {
		t.Fatalf("no history must yield no score, got %v %v", score, parts)
	}
	hist := []model.Check{{OK: true}, {OK: true}, {OK: true}, {OK: true}}
	rate, score, parts := scoreBreakdownOf(hist, 200, true, 100, true)
	if rate != 1 {
		t.Fatalf("rate = %v, want 1", rate)
	}
	want := map[string]float64{"uptime": 55, "latency": 14.4, "search": 10, "catalogue": 10, "playback": 10}
	if !reflect.DeepEqual(parts, want) {
		t.Fatalf("parts = %v, want %v", parts, want)
	}
	if score != 99.4 {
		t.Fatalf("score = %v, want 99.4", score)
	}
	// Missing playback/search/catalogue contributions must be visible in parts,
	// never silently folded into another bucket.
	_, _, parts = scoreBreakdownOf(hist, 0, false, 0, false)
	if parts["playback"] != 0 || parts["search"] != 0 || parts["catalogue"] != 0 {
		t.Fatalf("disabled features must score zero: %v", parts)
	}
	if parts["latency"] <= 0 || parts["latency"] > 15 {
		t.Fatalf("latency fallback out of range: %v", parts["latency"])
	}
}

func TestCloneDuplicatesWithinBucketOnly(t *testing.T) {
	list := []model.Source{
		{ID: "a", Group: "18+"},
		{ID: "b", Group: "成人"},
	}
	results := []probe.Result{
		{State: "ok", Fingerprint: "same", LatencyMs: 120},
		{State: "ok", Fingerprint: "same", LatencyMs: 40},
	}
	out, count := cloneDuplicates(list, results)
	if count != 0 {
		t.Fatalf("same fingerprint across different buckets must not dedupe, got %d (%v)", count, out)
	}
	list = []model.Source{
		{ID: "slow", Group: "综合"},
		{ID: "fast", Group: "综合"},
		{ID: "down", Group: "综合"},
	}
	results = []probe.Result{
		{State: "ok", Fingerprint: "abc", LatencyMs: 300},
		{State: "ok", Fingerprint: "abc", LatencyMs: 90},
		{State: "down", Fingerprint: "abc"},
	}
	out, count = cloneDuplicates(list, results)
	if count != 1 || out[0] != "fast" || out[1] != "" || out[2] != "" {
		t.Fatalf("want slow->fast only, got count=%d out=%v", count, out)
	}
}

func TestValidateOverridesAndSets(t *testing.T) {
	apiA := "https://a.example.com/api.php/provide/vod"
	apiB := "https://b.example.com/api.php/provide/vod"
	ov := model.OverrideFile{
		Blocked:     []string{apiA, apiA},
		Whitelisted: []string{apiA},
		Pinned:      []string{apiB},
		Patch: []model.SourcePatch{
			{API: apiB, Group: "不存在"},
			{API: "not a url", Group: "综合"},
		},
	}
	warnings := validateOverrides(ov)
	joined := ""
	for _, w := range warnings {
		joined += w + "\n"
	}
	for _, want := range []string{"more than once", "both blocked and whitelisted", "unknown group", "invalid api"} {
		if !contains(joined, want) {
			t.Fatalf("missing warning %q in:\n%s", want, joined)
		}
	}
	white, pin := overrideSets(ov)
	if !white[gen.NormalizeAPI(apiA)] || white[gen.NormalizeAPI(apiB)] {
		t.Fatalf("whitelist set wrong: %v", white)
	}
	if !pin[gen.NormalizeAPI(apiB)] {
		t.Fatalf("pin set wrong: %v", pin)
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestWriteReportSplitsHistoryAndLoadReattaches(t *testing.T) {
	dir := t.TempDir()
	rep := &model.Report{
		UpdatedAt: "2026-12-01T00:00:00Z",
		Total:     1,
		Alive:     1,
		Sources: []model.Status{{
			ID: "a", Name: "A", API: "https://a.example.com/api.php/provide/vod", Group: "综合",
			Enabled: true, State: "ok", History: []model.Check{{T: "t1", OK: true, Ms: 10}, {T: "t2", OK: true, Ms: 20}},
		}},
	}
	if err := writeReport(dir, rep); err != nil {
		t.Fatal(err)
	}
	var public model.Report
	b, _ := os.ReadFile(filepath.Join(dir, "status.json"))
	if err := json.Unmarshal(b, &public); err != nil {
		t.Fatal(err)
	}
	if len(public.Sources[0].History) != 0 {
		t.Fatalf("status.json must not embed history")
	}
	var loaded model.Report
	if err := loadReport(dir, &loaded); err != nil {
		t.Fatal(err)
	}
	if len(loaded.Sources[0].History) != 2 || loaded.Sources[0].History[1].Ms != 20 {
		t.Fatalf("loadReport must reattach history, got %+v", loaded.Sources[0].History)
	}
	// Rebuilding unchanged report content must not rewrite status.json.
	info, _ := os.Stat(filepath.Join(dir, "status.json"))
	time.Sleep(10 * time.Millisecond)
	again := &model.Report{UpdatedAt: rep.UpdatedAt, Total: 1, Alive: 1, Sources: []model.Status{{
		ID: "a", Name: "A", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok",
	}}}
	if err := writeReport(dir, again); err != nil {
		t.Fatal(err)
	}
	info2, _ := os.Stat(filepath.Join(dir, "status.json"))
	if !info.ModTime().Equal(info2.ModTime()) {
		t.Fatalf("idempotent write should preserve mtime")
	}
}

func TestWriteChangesClassifiesTransitions(t *testing.T) {
	dir := t.TempDir()
	prev := model.Report{Sources: []model.Status{
		{Name: "A", API: "https://a.example.com/api.php/provide/vod", State: "ok"},
		{Name: "B", API: "https://b.example.com/api.php/provide/vod", State: "down"},
		{Name: "D", API: "https://d.example.com/api.php/provide/vod", State: "ok"},
	}}
	cur := model.Report{UpdatedAt: "2026-12-01T00:00:00Z", Sources: []model.Status{
		{Name: "A", API: "https://a.example.com/api.php/provide/vod", State: "down"},
		{Name: "B", API: "https://b.example.com/api.php/provide/vod", State: "ok"},
		{Name: "C", API: "https://c.example.com/api.php/provide/vod", State: "ok"},
		{Name: "X", API: "https://x.example.com/api.php/provide/vod", State: "ok", Blacklisted: true},
	}}
	path := filepath.Join(dir, "changes.json")
	if err := writeChanges(path, prev, cur, true); err != nil {
		t.Fatal(err)
	}
	var cs model.ChangeSummary
	b, _ := os.ReadFile(path)
	if err := json.Unmarshal(b, &cs); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(cs.Added, []string{"C"}) ||
		!reflect.DeepEqual(cs.Recovered, []string{"B"}) ||
		!reflect.DeepEqual(cs.Dropped, []string{"A"}) ||
		!reflect.DeepEqual(cs.Removed, []string{"D"}) {
		t.Fatalf("unexpected change summary: %+v", cs)
	}
}

func TestPruneHistoryRemovesOldCheckpoints(t *testing.T) {
	dir := t.TempDir()
	rep := &model.Report{
		UpdatedAt: "2026-12-01T00:00:00Z",
		Total:     1, Alive: 1,
		Live: []model.LiveStatus{{URL: "https://live.example.com/tv.m3u", OK: true}},
		Sources: []model.Status{{
			ID: "a", Name: "A", API: "https://a.example.com/api.php/provide/vod", Group: "综合", Enabled: true, State: "ok",
			History: []model.Check{{T: "2020-01-01T00:00:00Z", OK: true}, {T: "2026-12-01T00:00:00Z", OK: true}},
		}},
	}
	if err := writeReport(dir, rep); err != nil {
		t.Fatal(err)
	}
	if err := writeManifestAndFeed(dir, "o", "r", "m", rep, nil); err != nil {
		t.Fatal(err)
	}
	if err := pruneHistory(dir, 30); err != nil {
		t.Fatal(err)
	}
	var loaded model.Report
	if err := loadReport(dir, &loaded); err != nil {
		t.Fatal(err)
	}
	if len(loaded.Sources[0].History) != 1 || loaded.Sources[0].History[0].T != "2026-12-01T00:00:00Z" {
		t.Fatalf("old history point should be pruned, got %+v", loaded.Sources[0].History)
	}
	var m model.Manifest
	if err := gen.ReadJSON(filepath.Join(dir, "manifest.json"), &m); err != nil {
		t.Fatal(err)
	}
	histData, err := os.ReadFile(filepath.Join(dir, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(histData)
	digest := hex.EncodeToString(sum[:])
	found := false
	for _, f := range m.Files {
		if filepath.Base(filepath.FromSlash(f.Path)) == "history.json" {
			found = true
			if f.SHA256 != digest || f.Size != int64(len(histData)) {
				t.Fatalf("manifest history.json checksum was not refreshed after prune")
			}
		}
	}
	if !found {
		t.Fatalf("manifest has no history.json entry")
	}
}

func TestDoctorPassesOnHealthyWorkspace(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "api")
	srcDir := filepath.Join(root, "sources")
	if err := os.MkdirAll(srcDir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"feeds.json", "groups.json", "overrides.json", "live.json", "sources.json"} {
		if err := os.WriteFile(filepath.Join(srcDir, name), []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	rep := testReport("2026-12-01T00:00:00Z")
	rep.Live = []model.LiveStatus{{URL: testLiveURL, Name: "IPTV4 Live", OK: true}}
	lives := []model.Live{{Key: "iptv4", Name: "IPTV4 Live", URL: testLiveURL, Enabled: true}}
	if err := writeAllArtifacts(out, "looomix", "TVbox-Configs", "main", rep, lives); err != nil {
		t.Fatal(err)
	}
	if err := writeReport(out, rep); err != nil {
		t.Fatal(err)
	}
	if err := writeManifestAndFeed(out, "looomix", "TVbox-Configs", "main", rep, lives); err != nil {
		t.Fatal(err)
	}
	if err := runDoctor(out); err != nil {
		t.Fatalf("doctor should pass on a consistent workspace: %v", err)
	}
}
