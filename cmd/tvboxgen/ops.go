package main

import (
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/looomix/tvbox-configs/internal/gen"
	"github.com/looomix/tvbox-configs/internal/model"
	"github.com/looomix/tvbox-configs/internal/probe"
)

func envOr(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func uniqueSorted(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	seen := map[string]bool{}
	out := make([]string, 0, len(in))
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	sort.Strings(out)
	return out
}

// overrideSets extracts the whitelist and pin sets from overrides.json.
func overrideSets(ov model.OverrideFile) (whitelist, pinned map[string]bool) {
	whitelist = map[string]bool{}
	pinned = map[string]bool{}
	for _, k := range ov.Whitelisted {
		if n := gen.NormalizeAPI(k); n != "" {
			whitelist[n] = true
		}
	}
	for _, k := range ov.Pinned {
		if n := gen.NormalizeAPI(k); n != "" {
			pinned[n] = true
		}
	}
	for _, p := range ov.Patch {
		n := gen.NormalizeAPI(p.API)
		if n == "" {
			continue
		}
		if p.Whitelist != nil {
			whitelist[n] = *p.Whitelist
		}
		if p.Pin != nil {
			pinned[n] = *p.Pin
		}
	}
	return whitelist, pinned
}

// isHTTPAPI reports whether raw is a plain http(s) URL without whitespace.
func isHTTPAPI(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	return (strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")) && !strings.ContainsAny(s, " \t\r\n")
}

// validateOverrides reports configuration mistakes early instead of silently
// ignoring a contributor's entry.
func validateOverrides(ov model.OverrideFile) []string {
	var warnings []string
	blocked := map[string]int{}
	for _, k := range ov.Blocked {
		if !isHTTPAPI(k) {
			warnings = append(warnings, fmt.Sprintf("blocked entry %q is not an http(s) API URL", k))
			continue
		}
		n := gen.NormalizeAPI(k)
		if n == "" {
			warnings = append(warnings, "blocked contains an invalid or empty API")
			continue
		}
		blocked[n]++
		if blocked[n] > 1 {
			warnings = append(warnings, fmt.Sprintf("blocked lists %s more than once", n))
		}
	}
	for _, k := range ov.Whitelisted {
		if !isHTTPAPI(k) {
			warnings = append(warnings, fmt.Sprintf("whitelisted entry %q is not an http(s) API URL", k))
		}
	}
	for _, k := range ov.Pinned {
		if !isHTTPAPI(k) {
			warnings = append(warnings, fmt.Sprintf("pinned entry %q is not an http(s) API URL", k))
		}
	}
	for _, s := range ov.Sources {
		if s.Group != "" && !gen.ValidGroup(s.Group) {
			warnings = append(warnings, fmt.Sprintf("source %s uses unknown group %q", s.API, s.Group))
		}
		if !isHTTPAPI(s.API) {
			warnings = append(warnings, fmt.Sprintf("source %q is not an http(s) API URL", s.API))
		}
	}
	white, _ := overrideSets(ov)
	for n := range blocked {
		if white[n] {
			warnings = append(warnings, fmt.Sprintf("%s is both blocked and whitelisted; blocked wins", n))
		}
	}
	for _, p := range ov.Patch {
		if gen.NormalizeAPI(p.API) == "" || !isHTTPAPI(p.API) {
			warnings = append(warnings, fmt.Sprintf("patch entry %q is an invalid api", p.API))
			continue
		}
		if p.Group != "" && !gen.ValidGroup(p.Group) {
			warnings = append(warnings, fmt.Sprintf("patch %s uses unknown group %q", p.API, p.Group))
		}
	}
	return warnings
}

// cloneDuplicates marks different hosts that return the same catalogue sample.
// Only verified sources with a non-empty fingerprint participate; the fastest
// member of each cluster stays canonical.
func cloneDuplicates(list []model.Source, results []probe.Result) ([]string, int) {
	out := make([]string, len(list))
	best := map[string]int{}
	for i := range list {
		if results[i].State != "ok" || results[i].Fingerprint == "" {
			continue
		}
		key := fmt.Sprintf("%d|%s", gen.BucketOf(list[i].Group), results[i].Fingerprint)
		if j, ok := best[key]; !ok {
			best[key] = i
		} else if betterResult(results[i], results[j]) {
			best[key] = i
		}
	}
	count := 0
	for i := range list {
		if results[i].State != "ok" || results[i].Fingerprint == "" {
			continue
		}
		key := fmt.Sprintf("%d|%s", gen.BucketOf(list[i].Group), results[i].Fingerprint)
		if j := best[key]; j != i {
			out[i] = list[j].ID
			count++
		}
	}
	return out, count
}

func betterResult(a, b probe.Result) bool {
	if a.LatencyMs != b.LatencyMs {
		if a.LatencyMs <= 0 {
			return false
		}
		if b.LatencyMs <= 0 {
			return true
		}
		return a.LatencyMs < b.LatencyMs
	}
	return a.Vods > b.Vods
}

// scoreBreakdownOf computes an explainable 0-100 health score:
// uptime 55, latency 15, searchability 10, catalogue size 10, playback 10.
func scoreBreakdownOf(hist []model.Check, latencyMs int, searchable bool, vods int, playable bool) (rate, score float64, parts map[string]float64) {
	if len(hist) == 0 {
		return 0, 0, nil
	}
	h := hist
	if len(h) > 30 {
		h = h[len(h)-30:]
	}
	okCount := 0
	for _, c := range h {
		if c.OK {
			okCount++
		}
	}
	rate = math.Round(float64(okCount)/float64(len(h))*1000) / 1000
	uptime := rate * 55
	lat := latencyMs
	if lat <= 0 {
		lat = 1500
	}
	if lat > 5000 {
		lat = 5000
	}
	latency := math.Max(0, 15-float64(lat)/1000.0*3)
	search := 0.0
	if searchable {
		search = 10
	}
	cat := 0.0
	if vods > 0 {
		cat = math.Min(float64(vods), 100) / 100 * 10
	}
	play := 0.0
	if playable {
		play = 10
	}
	score = uptime + latency + search + cat + play
	if score > 100 {
		score = 100
	}
	round := func(v float64) float64 { return math.Round(v*10) / 10 }
	parts = map[string]float64{
		"uptime":    round(uptime),
		"latency":   round(latency),
		"search":    round(search),
		"catalogue": round(cat),
		"playback":  round(play),
	}
	score = round(score)
	return rate, score, parts
}

func updateRegions(prev map[string]model.RegionSummary, region, stamp string, rep *model.Report) map[string]model.RegionSummary {
	out := map[string]model.RegionSummary{}
	for k, v := range prev {
		out[k] = v
	}
	out[region] = model.RegionSummary{
		Region: region, CheckedAt: stamp,
		Total: rep.Total, Alive: rep.Alive, Unverified: rep.Unverified, Dead: rep.Dead,
	}
	return out
}

// loadReport reads the compact status.json and re-attaches history.json, so
// callers keep the historical picture while clients only download live data.
func loadReport(outDir string, rep *model.Report) error {
	if err := gen.ReadJSON(filepath.Join(outDir, "status.json"), rep); err != nil {
		return err
	}
	var hf model.HistoryFile
	if err := gen.ReadJSON(filepath.Join(outDir, "history.json"), &hf); err == nil {
		for i := range rep.Sources {
			if hist, ok := hf.Histories[rep.Sources[i].ID]; ok && len(rep.Sources[i].History) == 0 {
				rep.Sources[i].History = hist
			}
		}
	}
	return nil
}

// writeReport splits public status from the bulky rolling history.
func writeReport(outDir string, rep *model.Report) error {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return err
	}
	public := *rep
	public.Sources = make([]model.Status, len(rep.Sources))
	copy(public.Sources, rep.Sources)
	hf := model.HistoryFile{Version: 1, UpdatedAt: rep.UpdatedAt, Histories: map[string][]model.Check{}}
	for i := range public.Sources {
		if len(public.Sources[i].History) > 0 {
			hf.Histories[public.Sources[i].ID] = append([]model.Check(nil), public.Sources[i].History...)
		}
		public.Sources[i].History = nil
	}
	if _, err := gen.WriteJSONIfChanged(filepath.Join(outDir, "status.json"), &public); err != nil {
		return err
	}
	_, err := gen.WriteJSONIfChanged(filepath.Join(outDir, "history.json"), &hf)
	return err
}

func recomputeScores(rep *model.Report) {
	for i := range rep.Sources {
		st := &rep.Sources[i]
		st.Streak = streakOf(st.History)
		st.SuccessRate, st.Score, st.ScoreParts = scoreBreakdownOf(st.History, st.LatencyMs, st.Searchable, st.Vods, st.Playable)
	}
	assignPriorities(rep.Sources)
}

func syncLiveStatuses(rep *model.Report, lives []model.Live) {
	old := map[string]model.LiveStatus{}
	for _, l := range rep.Live {
		old[l.URL] = l
	}
	out := make([]model.LiveStatus, 0, len(lives))
	for _, l := range lives {
		if !l.Enabled || strings.TrimSpace(l.URL) == "" {
			continue
		}
		st, ok := old[l.URL]
		if !ok {
			st = model.LiveStatus{URL: l.URL}
		}
		st.Name = l.Name
		out = append(out, st)
	}
	rep.Live = out
}

func writeChanges(path string, prev, rep model.Report, hasPrev bool) error {
	cs := model.ChangeSummary{UpdatedAt: rep.UpdatedAt}
	prevByAPI := map[string]model.Status{}
	for _, s := range prev.Sources {
		prevByAPI[gen.NormalizeAPI(s.API)] = s
	}
	curByAPI := map[string]model.Status{}
	for _, s := range rep.Sources {
		curByAPI[gen.NormalizeAPI(s.API)] = s
	}
	addName := func(dst *[]string, s model.Status) { *dst = append(*dst, s.Name) }
	for k, s := range curByAPI {
		p, ok := prevByAPI[k]
		if !hasPrev || !ok {
			if s.State == "ok" && !s.Blacklisted {
				addName(&cs.Added, s)
			}
			continue
		}
		if p.State != "ok" && s.State == "ok" && !s.Blacklisted {
			addName(&cs.Recovered, s)
		}
		if p.State == "ok" && !p.Blacklisted && (s.State != "ok" || s.Blacklisted) {
			addName(&cs.Dropped, s)
		}
	}
	for k, p := range prevByAPI {
		if _, ok := curByAPI[k]; !ok {
			addName(&cs.Removed, p)
		}
	}
	sort.Strings(cs.Added)
	sort.Strings(cs.Recovered)
	sort.Strings(cs.Dropped)
	sort.Strings(cs.Removed)
	_, err := gen.WriteJSONIfChanged(path, &cs)
	return err
}

func writeFeed(outDir string, owner, repo, branch string, rep *model.Report) error {
	var b strings.Builder
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	b.WriteString(`<feed xmlns="http://www.w3.org/2005/Atom">` + "\n")
	b.WriteString("  <title>TVbox-Configs 更新通知</title>\n")
	b.WriteString(fmt.Sprintf("  <link href=\"https://raw.githubusercontent.com/%s/%s/%s/api/feed.xml\" rel=\"self\"/>\n", owner, repo, branch))
	b.WriteString(fmt.Sprintf("  <updated>%s</updated>\n", rep.UpdatedAt))
	b.WriteString("  <id>https://github.com/" + owner + "/" + repo + "</id>\n")
	entry := func(id, title, kind string, n int, ts string) {
		b.WriteString("  <entry>\n")
		b.WriteString("    <id>" + xmlEscape(id) + "</id>\n")
		b.WriteString("    <title>" + xmlEscape(title) + "</title>\n")
		b.WriteString("    <updated>" + xmlEscape(ts) + "</updated>\n")
		b.WriteString("    <summary>" + xmlEscape(fmt.Sprintf("%s：%d 个源", kind, n)) + "</summary>\n")
		b.WriteString("  </entry>\n")
	}
	entry("general", "综合配置已更新", "general", len(gen.SitesOf(rep)), rep.UpdatedAt)
	entry("18plus", "18+ 配置已更新", "18+", len(gen.R18SitesOf(rep)), rep.UpdatedAt)
	entry("adult", "成人配置已更新", "adult", len(gen.AdultSitesOf(rep)), rep.UpdatedAt)
	b.WriteString("</feed>\n")
	_, err := gen.WriteTextIfChanged(filepath.Join(outDir, "feed.xml"), b.String())
	return err
}

func xmlEscape(s string) string {
	var b strings.Builder
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

// writeManifestAndFeed builds api/manifest.json with checksums for every file
// under the output directory, plus the Atom update feed.
func writeManifestAndFeed(outDir, owner, repo, branch string, rep *model.Report, lives []model.Live) error {
	if err := writeFeed(outDir, owner, repo, branch, rep); err != nil {
		return err
	}
	rawBase := fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/", owner, repo, branch)
	buckets := []model.ManifestBucket{
		{Name: "general", Path: "api/", Count: len(gen.SitesOf(rep)), ConfigURL: rawBase + "api/tvbox.json"},
		{Name: "general-lite", Path: "api/lite/", Count: len(gen.LiteSitesOf(rep, gen.BucketGeneral)), Lite: true, ConfigURL: rawBase + "api/lite/tvbox.json"},
		{Name: "18plus", Path: "api/18plus/", Count: len(gen.R18SitesOf(rep)), Restricted: true, ConfigURL: rawBase + "api/18plus/tvbox.json"},
		{Name: "18plus-lite", Path: "api/18plus/lite/", Count: len(gen.LiteSitesOf(rep, gen.BucketR18)), Lite: true, Restricted: true, ConfigURL: rawBase + "api/18plus/lite/tvbox.json"},
		{Name: "adult", Path: "api/adult/", Count: len(gen.AdultSitesOf(rep)), Restricted: true, ConfigURL: rawBase + "api/adult/tvbox.json"},
		{Name: "adult-lite", Path: "api/adult/lite/", Count: len(gen.LiteSitesOf(rep, gen.BucketAdult)), Lite: true, Restricted: true, ConfigURL: rawBase + "api/adult/lite/tvbox.json"},
	}
	m := model.Manifest{
		Version: "1", Generator: "tvboxgen/" + version, UpdatedAt: rep.UpdatedAt,
		Region: rep.Region, Total: rep.Total, Alive: rep.Alive, Unverified: rep.Unverified, Dead: rep.Dead,
		Deduped: rep.Deduped, CloneDeduped: rep.CloneDeduped, Buckets: buckets,
		LiveSources: len(lives), FeedsTotal: len(rep.Feeds),
		NextUpdateAt: rep.NextUpdateAt, NextDeepAt: rep.NextDeepAt,
	}
	for _, l := range rep.Live {
		if l.OK {
			m.LiveOK++
		}
	}
	for _, f := range rep.Feeds {
		if f.LastError == "" && f.Count > 0 {
			m.FeedsOK++
		}
	}
	files, err := manifestFiles(outDir)
	if err != nil {
		return err
	}
	m.Files = files
	_, err = gen.WriteJSONIfChanged(filepath.Join(outDir, "manifest.json"), &m)
	return err
}

// manifestFiles hashes every artifact under outDir (except manifest.json and
// dashboard.html). Paths are recorded relative to outDir's parent so custom
// output directory names still verify correctly.
func manifestFiles(outDir string) ([]model.ManifestFile, error) {
	absOut, err := filepath.Abs(outDir)
	if err != nil {
		return nil, err
	}
	prefix := filepath.Base(absOut)
	var files []model.ManifestFile
	err = filepath.Walk(absOut, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		rel, err := filepath.Rel(absOut, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "manifest.json" || rel == "dashboard.html" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		files = append(files, model.ManifestFile{
			Path: prefix + "/" + rel, Kind: manifestKind(rel), Size: info.Size(), SHA256: hex.EncodeToString(sum[:]),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// refreshManifestFiles re-hashes the output directory into an existing
// manifest without regenerating the published artifacts.
func refreshManifestFiles(outDir string) error {
	path := filepath.Join(outDir, "manifest.json")
	var m model.Manifest
	if err := gen.ReadJSON(path, &m); err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	files, err := manifestFiles(outDir)
	if err != nil {
		return err
	}
	m.Files = files
	_, err = gen.WriteJSONIfChanged(path, &m)
	return err
}

func manifestKind(rel string) string {
	base := filepath.Base(rel)
	switch {
	case strings.HasSuffix(base, ".json"):
		return "json"
	case strings.HasSuffix(base, ".txt"):
		return "text"
	case strings.HasSuffix(base, ".xml"):
		return "feed"
	default:
		return "file"
	}
}

// verifyArtifactsDir checks the manifest checksums and core files.
func verifyArtifactsDir(outDir string) error {
	var m model.Manifest
	if err := gen.ReadJSON(filepath.Join(outDir, "manifest.json"), &m); err != nil {
		return fmt.Errorf("read manifest: %w", err)
	}
	if len(m.Files) == 0 {
		return fmt.Errorf("manifest has no files")
	}
	absOut, err := filepath.Abs(outDir)
	if err != nil {
		return err
	}
	base := filepath.Dir(absOut)
	for _, f := range m.Files {
		path := filepath.Join(base, filepath.FromSlash(f.Path))
		data, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("missing %s: %w", f.Path, err)
		}
		sum := sha256.Sum256(data)
		if int64(len(data)) != f.Size || hex.EncodeToString(sum[:]) != f.SHA256 {
			return fmt.Errorf("checksum mismatch for %s", f.Path)
		}
	}
	for _, b := range m.Buckets {
		for _, name := range []string{"tvbox.json", "moontv.json", "libretv.json", "list.json", "index.json", "mirror.json", "healthy.json"} {
			var v any
			if err := gen.ReadJSON(filepath.Join(base, filepath.FromSlash(b.Path), name), &v); err != nil {
				return fmt.Errorf("%s%s invalid: %w", b.Path, name, err)
			}
		}
	}
	var rep model.Report
	if err := loadReport(absOut, &rep); err != nil {
		return fmt.Errorf("read status: %w", err)
	}
	if rep.Total != m.Total || rep.Alive != m.Alive || rep.Unverified != m.Unverified || rep.Dead != m.Dead {
		return fmt.Errorf("status/manifest counts disagree: status=%d/%d/%d/%d manifest=%d/%d/%d/%d",
			rep.Total, rep.Alive, rep.Unverified, rep.Dead, m.Total, m.Alive, m.Unverified, m.Dead)
	}
	fmt.Printf("verified %d files, %d buckets, %d sources (%d alive)\n", len(m.Files), len(m.Buckets), m.Total, m.Alive)
	return nil
}

func runDoctor(outDir string) error {
	fmt.Println("TVbox-Configs doctor")
	problems := 0
	check := func(name string, ok bool, detail string) {
		status := "ok"
		if !ok {
			status = "FAIL"
			problems++
		}
		fmt.Printf("  [%s] %-22s %s\n", status, name, detail)
	}
	var rep model.Report
	err := loadReport(outDir, &rep)
	check("status.json", err == nil, "readable report")
	if err == nil {
		check("sources", rep.Total > 0, fmt.Sprintf("%d total, %d alive, %d unverified, %d dead", rep.Total, rep.Alive, rep.Unverified, rep.Dead))
		liveOK := 0
		for _, l := range rep.Live {
			if l.OK {
				liveOK++
			}
		}
		check("live sources", len(rep.Live) > 0 && liveOK > 0, fmt.Sprintf("%d/%d ok", liveOK, len(rep.Live)))
		feedsOK := 0
		for _, f := range rep.Feeds {
			if f.LastError == "" && f.Count > 0 {
				feedsOK++
			}
		}
		check("feeds", feedsOK == len(rep.Feeds), fmt.Sprintf("%d/%d ok", feedsOK, len(rep.Feeds)))
	}
	var m model.Manifest
	merr := gen.ReadJSON(filepath.Join(outDir, "manifest.json"), &m)
	check("manifest.json", merr == nil && len(m.Files) > 0, "checksum manifest present")
	if merr == nil && len(m.Files) > 0 {
		if err := verifyArtifactsDir(outDir); err != nil {
			check("artifacts", false, err.Error())
		} else {
			check("artifacts", true, "checksums match")
		}
	}
	sourcesDir := filepath.Join(filepath.Dir(filepath.Clean(outDir)), "sources")
	for _, name := range []string{"feeds.json", "groups.json", "overrides.json", "live.json", "sources.json"} {
		var v any
		if err := gen.ReadJSON(filepath.Join(sourcesDir, name), &v); err != nil {
			check(name, false, err.Error())
		} else {
			check(name, true, "valid JSON")
		}
	}
	if problems > 0 {
		return fmt.Errorf("doctor found %d problem(s)", problems)
	}
	fmt.Println("all checks passed")
	return nil
}

func printChanges(path string) error {
	var cs model.ChangeSummary
	if err := gen.ReadJSON(path, &cs); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	fmt.Printf("source changes (%s)\n", cs.UpdatedAt)
	printList := func(label string, list []string) {
		fmt.Printf("%s (%d):\n", label, len(list))
		for _, n := range list {
			fmt.Printf("  - %s\n", n)
		}
	}
	printList("added", cs.Added)
	printList("recovered", cs.Recovered)
	printList("dropped", cs.Dropped)
	printList("removed", cs.Removed)
	return nil
}

func exportSourcesCSV(statusPath, outPath string) error {
	var rep model.Report
	if err := loadReport(filepath.Dir(statusPath), &rep); err != nil {
		return err
	}
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	w := csv.NewWriter(f)
	_ = w.Write([]string{"id", "name", "api", "group", "tags", "state", "reason", "latency_ms", "vods", "searchable", "playable", "score", "success_rate", "priority", "blacklisted", "whitelisted", "pinned", "region", "checked_at"})
	for _, s := range rep.Sources {
		_ = w.Write([]string{
			s.ID, s.Name, s.API, s.Group, strings.Join(s.Tags, ";"), s.State, s.Reason,
			strconv.Itoa(s.LatencyMs), strconv.Itoa(s.Vods), strconv.FormatBool(s.Searchable), strconv.FormatBool(s.Playable),
			fmt.Sprintf("%.1f", s.Score), fmt.Sprintf("%.2f", s.SuccessRate), strconv.Itoa(s.Priority),
			strconv.FormatBool(s.Blacklisted), strconv.FormatBool(s.Whitelisted), strconv.FormatBool(s.Pinned), s.Region, s.CheckedAt,
		})
	}
	w.Flush()
	if err := w.Error(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Printf("exported %d sources to %s\n", len(rep.Sources), outPath)
	return nil
}

func pruneHistory(outDir string, days int) error {
	var rep model.Report
	if err := loadReport(outDir, &rep); err != nil {
		return err
	}
	cutoff := time.Now().UTC().AddDate(0, 0, -days)
	removed := 0
	for i := range rep.Sources {
		hist := rep.Sources[i].History
		kept := make([]model.Check, 0, len(hist))
		for _, c := range hist {
			t, err := time.Parse(time.RFC3339, c.T)
			if err == nil && t.Before(cutoff) {
				removed++
				continue
			}
			kept = append(kept, c)
		}
		rep.Sources[i].History = kept
	}
	recomputeScores(&rep)
	if err := writeReport(outDir, &rep); err != nil {
		return err
	}
	if err := refreshManifestFiles(outDir); err != nil {
		return err
	}
	fmt.Printf("pruned %d history checkpoints older than %d days\n", removed, days)
	return nil
}

func recheckBlacklisted(rep *model.Report, timeout time.Duration) int {
	client := probe.NewClient(timeout)
	probe.SetPlaybackCheck(false)
	recovered := 0
	for i := range rep.Sources {
		s := &rep.Sources[i]
		if !s.Blacklisted {
			continue
		}
		oldState := s.State
		r := probe.Verify(client, s.API, time.Time{})
		s.CheckedAt = time.Now().UTC().Format(time.RFC3339)
		if r.State == "ok" {
			s.State, s.Reason, s.Blacklisted, s.Streak, s.BlacklistNote = "ok", "", false, 0, ""
			s.LatencyMs, s.Vods, s.Searchable = r.LatencyMs, r.Vods, r.Searchable
			s.Playable, s.PlayChecked, s.PlayURL = r.Playable, r.PlayChecked, r.PlayURL
			if len(r.Tags) > 0 {
				s.Tags = uniqueSorted(r.Tags)
			}
			s.LastOKAt = s.CheckedAt
			s.History = append(s.History, model.Check{T: s.CheckedAt, OK: true, Ms: r.LatencyMs})
			switch oldState {
			case "ok":
			case "limited":
				rep.Unverified--
			default:
				rep.Dead--
			}
			rep.Alive++
			recovered++
			fmt.Printf("recovered: %s (%s)\n", s.Name, s.API)
		}
	}
	if recovered > 0 {
		recomputeScores(rep)
	}
	fmt.Printf("rechecked blacklisted sources, recovered %d\n", recovered)
	return recovered
}
