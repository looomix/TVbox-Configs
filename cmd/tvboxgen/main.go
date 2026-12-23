// Command tvboxgen merges the local source list with optional remote lists,
// checks every endpoint, validates live playlists and writes the published
// artifacts (one config per client, plain text lists, health report, stats,
// category configs and the mirror list).
//
// The whole run is capped by -budget so a scheduled job always finishes fast.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/looomix/tvbox-configs/internal/feed"
	"github.com/looomix/tvbox-configs/internal/gen"
	"github.com/looomix/tvbox-configs/internal/mirror"
	"github.com/looomix/tvbox-configs/internal/model"
	"github.com/looomix/tvbox-configs/internal/probe"
	"github.com/looomix/tvbox-configs/internal/safehttp"
)

const (
	defaultLiveURL    = "https://live.hacks.tools/tv/iptv4.txt"
	defaultGroupsPath = "sources/groups.json"
	defaultOverrides  = "sources/overrides.json"
	defaultLivePath   = "sources/live.json"
	version           = "3.0.0"
)

func main() {
	sourcesPath := flag.String("sources", "sources/sources.json", "master source list")
	feedsPath := flag.String("feeds", "sources/feeds.json", "optional remote source lists")
	groupsPath := flag.String("groups", defaultGroupsPath, "classification rules file")
	overridesPath := flag.String("overrides", defaultOverrides, "manual overrides file")
	livePath := flag.String("live", defaultLivePath, "live playlist list")
	outDir := flag.String("out", "api", "output directory")
	interval := flag.Duration("interval", 360*time.Hour, "minimum gap between two real updates")
	deepInterval := flag.Duration("deep-interval", 360*time.Hour, "minimum gap between full deep checks")
	force := flag.Bool("force", false, "ignore the interval and run a full deep check now")
	timeout := flag.Duration("timeout", 8*time.Second, "per request timeout")
	workers := flag.Int("workers", 24, "parallel probes")
	budget := flag.Duration("budget", 240*time.Second, "hard cap for the whole run, 0 disables it")
	histLimit := flag.Int("history", 30, "check points kept per source")
	blacklistAfter := flag.Int("blacklist-after", 3, "consecutive failed checks before auto-blacklist, 0 disables")
	probeMirrors := flag.Bool("probe-mirrors", true, "measure mirror routes and re-order them by latency")
	dOwner, dRepo, dBranch := repoDefaults()
	owner := flag.String("owner", dOwner, "github owner used for mirror urls")
	repo := flag.String("repo", dRepo, "github repo used for mirror urls")
	branch := flag.String("branch", dBranch, "branch used for mirror urls")
	feedOnly := flag.Bool("feed-only", false, "only merge feeds into sources.json, do not probe")
	rebuild := flag.Bool("rebuild", false, "regenerate api/ from the existing status.json without probing")
	probeURL := flag.String("probe", "", "probe one api url only and exit")
	probeOut := flag.String("probe-out", "", "write the single probe result to this json file")
	showReport := flag.Bool("report", false, "print a summary of the latest api/status.json and exit")
	why := flag.String("why", "", "explain the latest status of one api url (or id) and exit")
	redo := flag.Bool("recheck-blacklisted", false, "reprobe auto-blacklisted sources and clear recovered ones")
	verifyPlayback := flag.Bool("verify-playback", true, "verify one sampled media link per healthy source")
	regionName := flag.String("region", envOr("TVBOX_REGION", "global"), "probe region label recorded in status.json")
	showDoctor := flag.Bool("doctor", false, "check configuration, artifacts and repository health")
	showDiff := flag.Bool("diff", false, "print the latest source change summary")
	exportCSV := flag.String("export", "", "export source status as CSV to this path and exit")
	pruneDays := flag.Int("prune-days", 0, "drop history checkpoints older than N days from status/history and exit")
	verifyArtifacts := flag.Bool("verify-artifacts", false, "verify generated artifacts, manifest checksums and schemas")
	importPath := flag.String("import", "", "import sources from a local list file into sources.json and exit")
	showVersion := flag.Bool("version", false, "print version and exit")
	flag.Parse()

	if *showVersion {
		fmt.Println(version)
		return
	}
	rel := func(name string) string { return filepath.Join(*outDir, name) }
	if *showReport {
		if err := printReport(rel("status.json")); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *why != "" {
		if err := explainSource(rel("status.json"), *why); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *showDoctor {
		if err := runDoctor(*outDir); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *showDiff {
		if err := printChanges(rel("changes.json")); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *verifyArtifacts {
		if err := verifyArtifactsDir(*outDir); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *exportCSV != "" {
		if err := exportSourcesCSV(rel("status.json"), *exportCSV); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *pruneDays > 0 {
		if err := pruneHistory(*outDir, *pruneDays); err != nil {
			fatal("%v", err)
		}
		return
	}
	if *importPath != "" {
		if err := importSources(*sourcesPath, *importPath); err != nil {
			fatal("%v", err)
		}
		return
	}

	probe.SetPlaybackCheck(*verifyPlayback)
	start := time.Now()
	var deadline time.Time
	if *budget > 0 {
		deadline = start.Add(*budget)
	}

	// Single source probe mode (CLI dogfooding / debugging).
	if *probeURL != "" {
		if !strings.HasPrefix(*probeURL, "http://") && !strings.HasPrefix(*probeURL, "https://") {
			fatal("probe url must start with http:// or https://")
		}
		r := probe.Verify(probe.NewClient(*timeout), *probeURL, time.Time{})
		res := model.ProbeResult{
			URL:       *probeURL,
			State:     r.State,
			Reason:    r.Reason,
			Vods:      r.Vods,
			LatencyMs: r.LatencyMs,
			CheckedAt: start.UTC().Format(time.RFC3339),
		}
		if *probeOut != "" {
			if err := gen.WriteJSON(*probeOut, res); err != nil {
				fatal("write %s: %v", *probeOut, err)
			}
		}
		fmt.Printf("probe %s -> %s, %d ms, %d results, reason=%s\n", res.URL, res.State, res.LatencyMs, res.Vods, res.Reason)
		return
	}

	// Classification and allowed groups come from sources/groups.json.
	loadGroupConfig(*groupsPath)
	var ov model.OverrideFile
	if err := gen.ReadJSON(*overridesPath, &ov); err != nil && !os.IsNotExist(err) {
		fmt.Printf("warn: overrides %s: %v\n", *overridesPath, err)
	}
	lives := loadLives(*livePath)

	var sf model.SourceFile
	if err := gen.ReadJSON(*sourcesPath, &sf); err != nil {
		fatal("read %s: %v", *sourcesPath, err)
	}

	var prev model.Report
	hasPrev := loadReport(*outDir, &prev) == nil
	if *rebuild {
		if !hasPrev {
			fatal("-rebuild requires an existing %s", rel("status.json"))
		}
		cleanSourceFile(&sf)
		if _, err := gen.WriteJSONIfChanged(*sourcesPath, sf); err != nil {
			fatal("write %s: %v", *sourcesPath, err)
		}
		syncLiveStatuses(&prev, lives)
		cleanReport(&prev)
		recomputeScores(&prev)
		if err := writeAllArtifacts(*outDir, *owner, *repo, *branch, &prev, lives); err != nil {
			fatal("write artifacts: %v", err)
		}
		if err := writeReport(*outDir, &prev); err != nil {
			fatal("write status.json: %v", err)
		}
		if err := writeStats(rel("stats.json"), &prev); err != nil {
			fatal("write stats.json: %v", err)
		}
		if _, err := os.Stat(rel("changes.json")); os.IsNotExist(err) {
			if err := writeChanges(rel("changes.json"), prev, prev, false); err != nil {
				fatal("write changes.json: %v", err)
			}
		}
		if err := writeManifestAndFeed(*outDir, *owner, *repo, *branch, &prev, lives); err != nil {
			fatal("write manifest: %v", err)
		}
		fmt.Printf("rebuilt %s from existing status.json (no probing)\n", *outDir)
		return
	}
	if *redo {
		if !hasPrev {
			fatal("-recheck-blacklisted requires an existing %s", rel("status.json"))
		}
		recheckBlacklisted(&prev, *timeout)
		if err := writeAllArtifacts(*outDir, *owner, *repo, *branch, &prev, lives); err != nil {
			fatal("write artifacts: %v", err)
		}
		if err := writeReport(*outDir, &prev); err != nil {
			fatal("write status.json: %v", err)
		}
		if err := writeManifestAndFeed(*outDir, *owner, *repo, *branch, &prev, lives); err != nil {
			fatal("write manifest: %v", err)
		}
		fmt.Printf("rechecked blacklisted sources in %s\n", *outDir)
		return
	}
	if !*force && !*feedOnly && hasPrev && prev.UpdatedAt != "" {
		if last, err := time.Parse(time.RFC3339, prev.UpdatedAt); err == nil {
			if next := last.Add(*interval); start.Before(next) {
				fmt.Printf("skip: last update %s, next update %s\n",
					last.Local().Format("2006-01-02 15:04"), next.Local().Format("2006-01-02 15:04"))
				return
			}
		}
	}

	deep := *force || !hasPrev || prev.DeepCheckedAt == "" || start.Sub(parseTime(prev.DeepCheckedAt)) >= *deepInterval
	mode := "quick"
	if deep {
		mode = "full"
	}

	removed := make(map[string]bool, len(sf.Removed))
	for _, k := range sf.Removed {
		removed[k] = true
	}
	blocked := make(map[string]bool, len(ov.Blocked))
	for _, k := range ov.Blocked {
		k = strings.TrimSpace(k)
		if k == "" {
			continue
		}
		if gen.NormalizeAPI(k) != "" {
			blocked[gen.NormalizeAPI(k)] = true
		}
	}
	for _, w := range validateOverrides(ov) {
		fmt.Printf("warn: overrides: %s\n", w)
	}
	overrideWhitelist, overridePinned := overrideSets(ov)

	// Live playlists are checked first with their own small slice of the budget,
	// so the source probe can never starve them (the old order left live_ok=0).
	liveDeadline := deadline
	if !deadline.IsZero() {
		ld := start.Add(*budget / 8)
		if ld.Before(deadline) {
			liveDeadline = ld
		}
	}
	liveStates := checkLives(lives, *timeout, liveDeadline)

	// Remote lists are merged after manual entries; feeds are optional.
	feedDeadline := deadline
	if !deadline.IsZero() {
		feedDeadline = start.Add(*budget * 2 / 5)
	}
	var ff model.FeedFile
	var fetched []model.Source
	var consumed []string
	var feedStates []model.FeedStatus
	if err := gen.ReadJSON(*feedsPath, &ff); err == nil {
		prevFeeds := map[string]model.FeedStatus{}
		for _, fs := range prev.Feeds {
			prevFeeds[fs.URL] = fs
		}
		fetched, consumed, feedStates = fetchFeeds(ff, *timeout, feedDeadline, start, prevFeeds)
	} else if !os.IsNotExist(err) {
		fmt.Printf("warn: feed file %s: %v\n", *feedsPath, err)
	}

	raw := make([]model.Source, 0, len(sf.Sources)+len(ov.Sources)+len(fetched))
	raw = append(raw, sf.Sources...)
	raw = append(raw, ov.Sources...)
	raw = append(raw, fetched...)

	kept := make([]model.Source, 0, len(raw))
	gone, blockedCount := 0, 0
	for _, s := range raw {
		key := gen.NormalizeAPI(s.API)
		if key == "" {
			continue
		}
		if removed[key] {
			// the user deleted this endpoint, so feeds must not bring it back
			gone++
			continue
		}
		if blocked[key] {
			blockedCount++
			continue
		}
		kept = append(kept, s)
	}
	// one entry per endpoint: the link decides, display names are never merged
	allList, dup := gen.Dedupe(kept)

	// 同一接口可能只在部分上游被标为 🔞/NSFW/18+：只要任一来源标注为受限分组，
	// 合并后仍归入对应受限分组，避免去重保留的第一条（未标图标）把它降回综合。
	// 18+ 接口优先于关键词成人判定，保证专门的 18+ 上游留在 18+ 分组。
	restrictedRanks := make(map[string]int)
	for _, s := range kept {
		key := gen.NormalizeAPI(s.API)
		if rank := model.RestrictedRank(s.Group); rank > restrictedRanks[key] {
			restrictedRanks[key] = rank
		}
	}
	for i := range allList {
		key := gen.NormalizeAPI(allList[i].API)
		if rank := restrictedRanks[key]; rank > 0 {
			if rank == model.RestrictedRank(model.GroupR18) {
				allList[i].Group = model.GroupR18
			} else {
				allList[i].Group = model.GroupAdult
			}
			continue
		}
		// Only regroup entries that still sit in the catch-all bucket; presets
		// from parse time (category/key based) are preserved.
		if allList[i].Group == "" || !gen.ValidGroup(allList[i].Group) {
			allList[i].Group = "综合"
		}
		if allList[i].Origin == "feed" && allList[i].Group == "综合" {
			if g := feed.GroupFor(allList[i].Name); g != "综合" {
				allList[i].Group = g
			}
		}
	}
	applyOverrides(kept, allList, ov.Patch)
	for i := range allList {
		allList[i].Name = model.CleanDisplayName(allList[i].Name, allList[i].API)
	}

	list := allList
	fromFeed := 0
	for _, s := range list {
		if s.Origin == "feed" {
			fromFeed++
		}
	}
	version := sf.Version
	if version == 0 {
		version = 1
	}
	saveSources := func() {
		newFile := model.SourceFile{Version: version, UpdatedAt: sf.UpdatedAt, Removed: sf.Removed, Sources: allList}
		changed, err := gen.WriteJSONIfChanged(*sourcesPath, newFile)
		if err != nil {
			fatal("write %s: %v", *sourcesPath, err)
		}
		if changed {
			fmt.Printf("updated %s\n", *sourcesPath)
		}
	}
	fmt.Printf("sources: %d read, %d deleted by user, %d blocked by overrides, %d duplicates removed, %d from feeds, %d to check\n",
		len(raw), gone, blockedCount, dup, fromFeed, len(list))

	// 订阅链接是一次性导入队列：抓取合并进 sources.json 后立刻清空。
	consumeFeeds(*feedsPath, ff, consumed)
	if *feedOnly {
		saveSources()
		return
	}

	prevByID := make(map[string]model.Status, len(prev.Sources))
	prevOK := make(map[string]bool, len(prev.Sources))
	oldByAPI := make(map[string]model.Status, len(prev.Sources))
	for _, s := range prev.Sources {
		prevByID[s.ID] = s
		if s.State == "ok" {
			prevOK[s.ID] = true
		}
		oldByAPI[gen.NormalizeAPI(s.API)] = s
	}

	probeStart := time.Now()
	results := probe.RunMode(list, *workers, *timeout, deadline, !deep, prevOK)

	// Alias failover: dedupe kept alternate URLs of the same endpoint; if the
	// primary fails, try the aliases before demoting the source.
	if deadline.IsZero() || time.Now().Before(deadline) {
		aliasClient := probe.NewClient(*timeout)
		for i := range list {
			if !list[i].Enabled || results[i].State == "ok" || len(list[i].Aliases) == 0 {
				continue
			}
			if !deadline.IsZero() && !time.Now().Before(deadline) {
				break
			}
			for attempt, alias := range list[i].Aliases {
				if attempt >= 2 {
					break
				}
				if r := probe.Verify(aliasClient, alias, deadline); r.State == "ok" {
					oldAPI := list[i].API
					list[i].API = alias
					list[i].Aliases = replaceAlias(list[i].Aliases, alias, oldAPI)
					results[i] = r
					fmt.Printf("alias failover: %s -> %s\n", list[i].Name, alias)
					break
				}
			}
		}
	}

	// Live statuses were already collected before probing so they always get budget.
	liveStates = updateLiveNames(liveStates, lives)

	// Measure mirrors against an existing small artifact (or README on first run)
	// and re-order routes so reachable mirrors lead.
	var mirrorStates []model.MirrorStatus
	if *probeMirrors {
		probeTarget := "README.md"
		if _, err := os.Stat(rel("status.json")); err == nil {
			probeTarget = "api/status.json"
		}
		mc := safehttp.NewClient(3*time.Second, true, false)
		mirrorStates = mirror.Probe(mc, *owner, *repo, *branch, probeTarget)
	}

	// Cross-host clone detection: two different domains that return the same
	// top titles are almost always mirrors of one library. Keep the fastest as
	// canonical and record the other as duplicate_of instead of publishing noise.
	cloneOf, cloneCount := cloneDuplicates(list, results)

	// Build status records with rolling health metrics.
	nowStamp := start.UTC().Format(time.RFC3339)
	rep := &model.Report{
		UpdatedAt:         nowStamp,
		NextUpdateAt:      start.Add(*interval).UTC().Format(time.RFC3339),
		IntervalHours:     int(math.Round(interval.Hours())),
		Mode:              mode,
		Region:            *regionName,
		DeepIntervalHours: int(math.Round(deepInterval.Hours())),
		NextDeepAt:        start.Add(*deepInterval).UTC().Format(time.RFC3339),
		Total:             len(list),
		FromFeed:          fromFeed,
		Deduped:           dup,
		CloneDeduped:      cloneCount,
		Feeds:             feedStates,
		Live:              liveStates,
		MirrorRoutes:      mirrorStates,
		Sources:           make([]model.Status, 0, len(list)),
	}
	if deep {
		rep.DeepCheckedAt = nowStamp
	} else {
		rep.DeepCheckedAt = prev.DeepCheckedAt
		rep.NextDeepAt = prev.NextDeepAt
	}

	for i, s := range list {
		r := results[i]
		old := prevByID[s.ID]
		if old.ID == "" {
			old = oldByAPI[gen.NormalizeAPI(s.API)]
		}
		tags := append([]string(nil), r.Tags...)
		if len(tags) == 0 && (r.State == "limited" || r.Reason == probe.ReasonBudget) {
			tags = append(tags, old.Tags...)
		}
		tags = uniqueSorted(tags)
		st := model.Status{
			ID:          s.ID,
			Name:        model.CleanDisplayName(s.Name, s.API),
			API:         s.API,
			Group:       s.Group,
			Note:        s.Note,
			Origin:      s.Origin,
			Enabled:     s.Enabled,
			State:       r.State,
			Reason:      r.Reason,
			LatencyMs:   r.LatencyMs,
			Vods:        r.Vods,
			Searchable:  r.Searchable,
			Playable:    r.Playable,
			PlayChecked: r.PlayChecked,
			PlayURL:     r.PlayURL,
			Tags:        tags,
			Region:      *regionName,
			CheckedAt:   nowStamp,
			DuplicateOf: cloneOf[i],
			Aliases:     append([]string(nil), s.Aliases...),
		}
		if s.Enabled {
			st.History = gen.AppendCheckState(old.History, r.State, r.LatencyMs, start, *histLimit)
			st.Streak = streakOf(st.History)
		} else {
			st.History = old.History
		}
		st.FirstSeen = old.FirstSeen
		if st.FirstSeen == "" {
			st.FirstSeen = nowStamp
		}
		st.LastOKAt = old.LastOKAt
		if r.State == "ok" {
			st.LastOKAt = nowStamp
		}
		key := gen.NormalizeAPI(s.API)
		pinned := overridePinned[key]
		manualWhite := overrideWhitelist[key]
		st.Pinned = pinned
		st.SuccessRate, st.Score, st.ScoreParts = scoreBreakdownOf(st.History, st.LatencyMs, st.Searchable, st.Vods, st.Playable, st.State == "ok" && s.Enabled)
		if manualWhite {
			st.Whitelisted = true
		} else if s.Enabled && st.State == "ok" && st.Searchable && st.SuccessRate >= 0.9 && st.LatencyMs > 0 && st.LatencyMs <= 1500 {
			st.Whitelisted = true
		}
		// Only explicit down streaks blacklist a source. Limited observations are
		// transient (timeout/DNS/anti-bot) and never count towards the streak.
		if s.Enabled && !st.Whitelisted && !st.Pinned && *blacklistAfter > 0 && st.Streak >= *blacklistAfter {
			st.Blacklisted = true
			st.BlacklistNote = fmt.Sprintf("%d consecutive failed checks", st.Streak)
		}
		switch {
		case !s.Enabled:
		case st.State == "ok":
			rep.Alive++
		case st.State == "limited":
			rep.Unverified++
		default:
			rep.Dead++
		}
		rep.Sources = append(rep.Sources, st)
	}
	assignPriorities(rep.Sources)
	rep.Regions = updateRegions(prev.Regions, *regionName, nowStamp, rep)
	rep.DurationMs = time.Since(probeStart).Milliseconds()

	saveSources()

	if err := writeAllArtifacts(*outDir, *owner, *repo, *branch, rep, lives); err != nil {
		fatal("write artifacts: %v", err)
	}
	if err := writeReport(*outDir, rep); err != nil {
		fatal("write status.json: %v", err)
	}
	if err := writeStats(rel("stats.json"), rep); err != nil {
		fatal("write stats.json: %v", err)
	}
	if err := writeChanges(rel("changes.json"), prev, *rep, hasPrev); err != nil {
		fatal("write changes.json: %v", err)
	}
	if err := writeManifestAndFeed(*outDir, *owner, *repo, *branch, rep, lives); err != nil {
		fatal("write manifest: %v", err)
	}
	notifyWebhook(rep, &prev, hasPrev)

	fmt.Printf("done [%s]: %d verified / %d unverified / %d dead, %d sites + %d r18 sites + %d adult sites published, %d lives, %.1fs total\n",
		mode, rep.Alive, rep.Unverified, rep.Dead, len(gen.SitesOf(rep)), len(gen.R18SitesOf(rep)), len(gen.AdultSitesOf(rep)), len(lives), time.Since(start).Seconds())
	if reasons := reasonSummary(rep); reasons != "" {
		fmt.Printf("not-ok reasons: %s\n", reasons)
	}
	if !deadline.IsZero() && time.Now().After(deadline) {
		fmt.Printf("budget %s reached: sources without a verdict stay unverified, raise -budget or -workers for full coverage\n", *budget)
	}
}

func fatal(format string, args ...any) {
	fmt.Printf("error: "+format+"\n", args...)
	os.Exit(1)
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}

// loadGroupConfig reads sources/groups.json and applies rules and vocabulary.
func loadGroupConfig(path string) {
	var cfg model.GroupConfig
	if err := gen.ReadJSON(path, &cfg); err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("warn: groups %s: %v\n", path, err)
		}
		cfg = feed.DefaultGroupConfig()
	}
	if len(cfg.Groups) == 0 {
		cfg.Groups = feed.DefaultGroupConfig().Groups
	}
	if len(cfg.Rules) == 0 {
		cfg.Rules = feed.DefaultGroupConfig().Rules
	}
	gen.SetAllowedGroups(cfg.Groups)
	feed.SetGroupConfig(cfg)
}

// loadLives reads sources/live.json and falls back to the default playlist.
func loadLives(path string) []model.Live {
	var lf model.LiveFile
	if err := gen.ReadJSON(path, &lf); err != nil {
		if !os.IsNotExist(err) {
			fmt.Printf("warn: live %s: %v\n", path, err)
		}
		return []model.Live{{Key: "iptv4", Name: "IPTV4 Live", URL: defaultLiveURL, Enabled: true}}
	}
	out := make([]model.Live, 0, len(lf.Lives))
	for _, l := range lf.Lives {
		l.URL = strings.TrimSpace(l.URL)
		l.Name = strings.TrimSpace(l.Name)
		if l.URL == "" {
			continue
		}
		if l.Key == "" {
			l.Key = "live"
		}
		if l.Name == "" {
			l.Name = "Live TV"
		}
		out = append(out, l)
	}
	return out
}

// applyOverrides patches sources matched by normalized API key.
func applyOverrides(before, list []model.Source, patches []model.SourcePatch) {
	// Track restricted markers from raw upstream before dedupe so a patch cannot
	// downgrade a restricted source back into the general list.
	restricted := map[string]bool{}
	for _, s := range before {
		if gen.IsRestrictedGroup(s.Group) {
			restricted[gen.NormalizeAPI(s.API)] = true
		}
	}
	for _, p := range patches {
		key := gen.NormalizeAPI(p.API)
		if key == "" {
			continue
		}
		for i := range list {
			if gen.NormalizeAPI(list[i].API) != key {
				continue
			}
			if name := strings.TrimSpace(p.Name); name != "" {
				list[i].Name = sanitizeName(name)
			}
			if group := strings.TrimSpace(p.Group); group != "" && gen.ValidGroup(group) {
				if gen.IsRestrictedGroup(group) || !restricted[key] {
					list[i].Group = group
				}
			}
			if p.Note != "" {
				list[i].Note = p.Note
			}
			if p.Enabled != nil {
				list[i].Enabled = *p.Enabled
			}
		}
	}
}

func sanitizeName(s string) string {
	s = strings.NewReplacer("\r", " ", "\n", " ", "\t", " ").Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	if r := []rune(s); len(r) > 60 {
		s = string(r[:60])
	}
	return strings.TrimSpace(s)
}

// cleanSourceFile applies the display-name cleanup to stored manual sources.
func cleanSourceFile(sf *model.SourceFile) {
	for i := range sf.Sources {
		sf.Sources[i].Name = model.CleanDisplayName(sf.Sources[i].Name, sf.Sources[i].API)
	}
}

// cleanReport tidies the human-facing fields of a status report: display
// names, history timestamps (UTC, sorted), aliases (sorted, unique) and mirror
// route labels.
func cleanReport(rep *model.Report) {
	nameMap := map[string]string{
		"gh-proxy 加速": "gh-proxy", "jsDelivr CDN": "jsDelivr CDN", "Raw 直连": "Raw",
		"ghproxy 加速": "ghproxy", "ghfast 加速": "ghfast",
	}
	for i := range rep.MirrorRoutes {
		if n, ok := nameMap[rep.MirrorRoutes[i].Name]; ok {
			rep.MirrorRoutes[i].Name = n
		}
	}
	for i := range rep.Sources {
		st := &rep.Sources[i]
		st.Name = model.CleanDisplayName(st.Name, st.API)
		st.History = normalizeHistory(st.History)
		st.Tags = uniqueSorted(st.Tags)
		if len(st.Aliases) > 0 {
			seen := map[string]bool{}
			out := make([]string, 0, len(st.Aliases))
			for _, a := range st.Aliases {
				a = strings.TrimSpace(a)
				if a != "" && !seen[a] {
					seen[a] = true
					out = append(out, a)
				}
			}
			sort.Strings(out)
			st.Aliases = out
		}
	}
}

// normalizeHistory keeps check timestamps in UTC RFC3339 and sorted oldest to
// newest, removing duplicates so success-rate calculations stay stable.
func normalizeHistory(hist []model.Check) []model.Check {
	if len(hist) == 0 {
		return hist
	}
	type row struct {
		c model.Check
		t time.Time
	}
	rows := make([]row, 0, len(hist))
	for _, c := range hist {
		t, err := time.Parse(time.RFC3339, c.T)
		if err != nil {
			t = parseTime(c.T)
		}
		c.T = t.UTC().Format(time.RFC3339)
		rows = append(rows, row{c: c, t: t})
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].t.Before(rows[j].t) })
	out := make([]model.Check, 0, len(rows))
	for _, r := range rows {
		if n := len(out); n > 0 && out[n-1].T == r.c.T {
			out[n-1] = r.c
			continue
		}
		out = append(out, r.c)
	}
	return out
}

func replaceAlias(aliases []string, used, old string) []string {
	out := make([]string, 0, len(aliases))
	for _, a := range aliases {
		if a == used {
			if old != "" && old != used {
				out = append(out, old)
			}
			continue
		}
		out = append(out, a)
	}
	return out
}

// streakOf counts the trailing run of consecutive failed (down) checks ending
// at the newest one. A limited observation or a success breaks the run.
func streakOf(hist []model.Check) int {
	n := 0
	for i := len(hist) - 1; i >= 0; i-- {
		if hist[i].OK || hist[i].Limited {
			break
		}
		n++
	}
	return n
}

// scoreOf computes the rolling success rate (last 30 checks) and a 0-100+
// health score. Searchable sources and fast responses score higher; a source
// with no history (disabled / never probed) scores 0.
func scoreOf(hist []model.Check, latencyMs int, searchable bool, currentlyOK bool) (rate, score float64) {
	if len(hist) == 0 {
		return 0, 0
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
	if !currentlyOK && latencyMs > 0 {
		// Still use latency, a slow-but-working source is not penalised to 0.
	}
	lat := latencyMs
	if lat < 0 {
		lat = 0
	}
	if lat > 10000 {
		lat = 10000
	}
	score = rate*100 - float64(lat)/1000.0*2
	if searchable {
		score += 5
	}
	if score < 0 {
		score = 0
	}
	score = math.Round(score*10) / 10
	return rate, score
}

// assignPriorities ranks enabled sources by score (then latency) 1..N.
func assignPriorities(list []model.Status) {
	idx := make([]int, 0, len(list))
	for i := range list {
		list[i].Priority = 0
		if list[i].Enabled {
			idx = append(idx, i)
		}
	}
	sort.SliceStable(idx, func(a, b int) bool {
		x, y := list[idx[a]], list[idx[b]]
		if x.Pinned != y.Pinned {
			return x.Pinned
		}
		if x.Score != y.Score {
			return x.Score > y.Score
		}
		if x.LatencyMs != y.LatencyMs {
			return x.LatencyMs < y.LatencyMs
		}
		return x.Name < y.Name
	})
	for rank, i := range idx {
		list[i].Priority = rank + 1
	}
}

// reasonSummary counts why enabled sources did not verify, so one cloud run is
// diagnosable from its log without opening every record.
func reasonSummary(rep *model.Report) string {
	counts := map[string]int{}
	for _, s := range rep.Sources {
		if s.Enabled && s.State != "ok" && s.Reason != "" {
			counts[s.Reason]++
		}
	}
	if len(counts) == 0 {
		return ""
	}
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%d", k, counts[k]))
	}
	return strings.Join(parts, " ")
}

// fetchFeeds downloads every enabled remote list in parallel and caps each
// request by the remaining budget. It returns sources, consumed URLs and one
// health record per enabled feed. A feed with Group "18+" or "成人" pins every
// parsed source to that restricted bucket.
func fetchFeeds(ff model.FeedFile, timeout time.Duration, deadline time.Time, now time.Time, prev map[string]model.FeedStatus) ([]model.Source, []string, []model.FeedStatus) {
	jobs := make([]model.Feed, 0, len(ff.Feeds))
	seen := make(map[string]bool, len(ff.Feeds))
	for _, f := range ff.Feeds {
		u := strings.TrimRight(strings.TrimSpace(f.URL), "/")
		if !f.Enabled || u == "" || seen[u] {
			continue
		}
		seen[u] = true
		f.URL = u
		f.Group = strings.TrimSpace(f.Group)
		if f.Group != model.GroupR18 && f.Group != model.GroupAdult {
			f.Group = ""
		}
		jobs = append(jobs, f)
	}
	if len(jobs) == 0 {
		return nil, nil, nil
	}
	limit := timeout * 5
	if limit < 10*time.Second {
		limit = 10 * time.Second
	}
	results := make([][]model.Source, len(jobs))
	states := make([]model.FeedStatus, len(jobs))
	fetched := make([]bool, len(jobs))
	var wg sync.WaitGroup
	slots := make(chan struct{}, 6)
	for i := range jobs {
		states[i] = model.FeedStatus{Name: jobs[i].Name, URL: jobs[i].URL, Group: jobs[i].Group, CheckedAt: now.UTC().Format(time.RFC3339)}
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			p := prev[jobs[i].URL]
			states[i].Persistent = jobs[i].Persistent
			states[i].FailedRuns = p.FailedRuns
			if p.FailedRuns >= 3 && p.LastError != "" {
				if ts := parseTime(p.CheckedAt); !ts.IsZero() && now.Sub(ts) < 24*time.Hour {
					states[i].Status = "quarantined"
					states[i].Quarantined = true
					states[i].LastError = "quarantined after repeated failures"
					states[i].LastOKAt = p.LastOKAt
					states[i].Stale = staleFeed(p, now)
					return
				}
			}
			t := limit
			if !deadline.IsZero() {
				if left := time.Until(deadline); left < t {
					if left < 2*time.Second {
						states[i].LastError = "budget exhausted"
						states[i].Status = "budget"
						states[i].LastOKAt = p.LastOKAt
						states[i].Stale = staleFeed(p, now)
						return
					}
					t = left
				}
			}
			start := time.Now()
			items, err := feed.Fetch(jobs[i].URL, t)
			states[i].DurationMs = time.Since(start).Milliseconds()
			if err != nil {
				fmt.Printf("feed %s failed: %v\n", jobs[i].Name, err)
				states[i].LastError = shortError(err)
				states[i].Status = "error"
				states[i].FailedRuns = p.FailedRuns + 1
				states[i].Quarantined = states[i].FailedRuns >= 3
				states[i].LastOKAt = p.LastOKAt
				states[i].Stale = staleFeed(p, now)
				return
			}
			fmt.Printf("feed %s -> %d entries\n", jobs[i].Name, len(items))
			if len(items) > 0 {
				applyFeedGroup(items, jobs[i].Group)
				results[i] = items
				fetched[i] = true
				states[i].Count = len(items)
				states[i].Status = "ok"
				states[i].FailedRuns = 0
				states[i].Quarantined = false
				states[i].LastError = ""
				states[i].LastOKAt = now.UTC().Format(time.RFC3339)
			} else {
				states[i].LastError = "empty list"
				states[i].Status = "error"
				states[i].FailedRuns = p.FailedRuns + 1
				states[i].Quarantined = states[i].FailedRuns >= 3
				states[i].LastOKAt = p.LastOKAt
				states[i].Stale = staleFeed(p, now)
			}
		}(i)
	}
	wg.Wait()
	var out []model.Source
	var consumed []string
	for i := range jobs {
		if fetched[i] {
			consumed = append(consumed, jobs[i].URL)
		}
		out = append(out, results[i]...)
	}
	return out, consumed, states
}

// applyFeedGroup pins parsed sources to a restricted bucket when the feed
// explicitly declares one ("18+" or "成人"); other group hints are ignored.
func applyFeedGroup(items []model.Source, group string) {
	group = strings.TrimSpace(group)
	if group != model.GroupR18 && group != model.GroupAdult {
		return
	}
	for i := range items {
		items[i].Group = group
	}
}

func staleFeed(prev model.FeedStatus, now time.Time) bool {
	lastOK := prev.LastOKAt
	if lastOK == "" {
		return true
	}
	t := parseTime(lastOK)
	if t.IsZero() {
		return true
	}
	return now.Sub(t) > 7*24*time.Hour
}

func shortError(err error) string {
	if err == nil {
		return ""
	}
	s := err.Error()
	if len(s) > 160 {
		s = s[:160]
	}
	return strings.TrimSpace(s)
}

// consumeFeeds removes successfully fetched feeds from the one-shot queue and
// writes the rest back. Failed feeds stay so the next run can retry them.
func consumeFeeds(path string, ff model.FeedFile, consumed []string) {
	if len(ff.Feeds) == 0 || len(consumed) == 0 {
		return
	}
	done := make(map[string]bool, len(consumed))
	for _, u := range consumed {
		done[u] = true
	}
	left := make([]model.Feed, 0, len(ff.Feeds))
	for _, f := range ff.Feeds {
		if !f.Persistent && done[strings.TrimRight(strings.TrimSpace(f.URL), "/")] {
			continue
		}
		left = append(left, f)
	}
	if len(left) == len(ff.Feeds) {
		return
	}
	doc := model.FeedFile{Version: ff.Version, Feeds: left}
	if doc.Version == 0 {
		doc.Version = 1
	}
	if err := gen.WriteJSON(path, doc); err != nil {
		fmt.Printf("warn: update %s: %v\n", path, err)
	}
}

// checkLives downloads each enabled live playlist and counts channels.
func checkLives(lives []model.Live, timeout time.Duration, deadline time.Time) []model.LiveStatus {
	if len(lives) == 0 {
		return nil
	}
	if timeout <= 0 {
		timeout = 8 * time.Second
	}
	client := safehttp.NewClient(timeout, true, false)
	out := make([]model.LiveStatus, 0, len(lives))
	now := time.Now().UTC().Format(time.RFC3339)
	for _, l := range lives {
		if !l.Enabled {
			continue
		}
		st := model.LiveStatus{Name: l.Name, URL: l.URL, CheckedAt: now}
		if !deadline.IsZero() && time.Now().After(deadline) {
			st.Reason = "budget"
			out = append(out, st)
			continue
		}
		start := time.Now()
		req, err := http.NewRequest(http.MethodGet, l.URL, nil)
		if err != nil {
			st.Reason = "bad_url"
			out = append(out, st)
			continue
		}
		req.Header.Set("User-Agent", "TVbox-Configs live checker")
		resp, err := client.Do(req)
		if err != nil {
			st.Reason = "conn"
			out = append(out, st)
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		resp.Body.Close()
		st.LatencyMs = int(time.Since(start).Milliseconds())
		if readErr != nil {
			st.Reason = "conn"
		} else if resp.StatusCode != http.StatusOK {
			st.Reason = fmt.Sprintf("http_%d", resp.StatusCode)
		} else {
			st.Channels = countChannels(body)
			if st.Channels > 0 {
				st.OK = true
			} else {
				st.Reason = "empty"
			}
		}
		out = append(out, st)
	}
	return out
}

func countChannels(body []byte) int {
	n := 0
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.Contains(line, "http://") || strings.Contains(line, "https://") {
			n++
		}
	}
	return n
}

// repoDefaults reads the repository identity from the environment, so a fork's
// own subscription links are generated instead of the upstream ones.
func repoDefaults() (owner, repo, branch string) {
	owner, repo, branch = "looomix", "TVbox-Configs", "main"
	if full := strings.TrimSpace(os.Getenv("GITHUB_REPOSITORY")); full != "" {
		if i := strings.Index(full, "/"); i > 0 {
			owner, repo = full[:i], full[i+1:]
		}
	}
	if ref := strings.TrimSpace(os.Getenv("GITHUB_REF_NAME")); ref != "" && !strings.Contains(ref, "/") {
		branch = ref
	}
	return owner, repo, branch
}

// writeAllArtifacts writes full + lite buckets for general, 18+ and adult
// sources, category configs, stats and the root status report.
func writeAllArtifacts(outDir, owner, repo, branch string, rep *model.Report, lives []model.Live) error {
	generalFull := gen.SitesOf(rep)
	r18Full := gen.R18SitesOf(rep)
	adultFull := gen.AdultSitesOf(rep)
	generalLite := gen.LiteSitesOf(rep, gen.BucketGeneral)
	r18Lite := gen.LiteSitesOf(rep, gen.BucketR18)
	adultLite := gen.LiteSitesOf(rep, gen.BucketAdult)

	type bucket struct {
		dir        string
		urlPrefix  string
		sites      []model.Site
		kind       gen.Bucket
		indexName  string
		multiTitle string
	}
	buckets := []bucket{
		{
			dir: outDir, urlPrefix: "api/", sites: generalFull, kind: gen.BucketGeneral,
			indexName:  "TVbox-Configs subscription index",
			multiTitle: "# TVbox-Configs multi-repo entry (name,config URL)\n",
		},
		{
			dir: filepath.Join(outDir, "lite"), urlPrefix: "api/lite/", sites: generalLite, kind: gen.BucketGeneral,
			indexName:  "TVbox-Configs lite subscription index",
			multiTitle: "# TVbox-Configs lite multi-repo entry (high-stability sources)\n",
		},
		{
			dir: filepath.Join(outDir, "18plus"), urlPrefix: "api/18plus/", sites: r18Full, kind: gen.BucketR18,
			indexName:  "TVbox-Configs 18+ subscription index",
			multiTitle: "# TVbox-Configs 18+ multi-repo entry (name,config URL)\n",
		},
		{
			dir: filepath.Join(outDir, "18plus", "lite"), urlPrefix: "api/18plus/lite/", sites: r18Lite, kind: gen.BucketR18,
			indexName:  "TVbox-Configs 18+ lite subscription index",
			multiTitle: "# TVbox-Configs 18+ lite multi-repo entry\n",
		},
		{
			dir: filepath.Join(outDir, "adult"), urlPrefix: "api/adult/", sites: adultFull, kind: gen.BucketAdult,
			indexName:  "TVbox-Configs adult subscription index",
			multiTitle: "# TVbox-Configs adult multi-repo entry (name,config URL)\n",
		},
		{
			dir: filepath.Join(outDir, "adult", "lite"), urlPrefix: "api/adult/lite/", sites: adultLite, kind: gen.BucketAdult,
			indexName:  "TVbox-Configs adult lite subscription index",
			multiTitle: "# TVbox-Configs adult lite multi-repo entry\n",
		},
	}
	for _, b := range buckets {
		if err := writeBucket(b.dir, b.urlPrefix, owner, repo, branch, rep, b.sites, lives, b.kind, b.indexName, b.multiTitle); err != nil {
			return err
		}
	}
	notice := "# Restricted content (18+)\n\nThis directory contains adult-oriented source indexes. By accessing it you confirm that you are of legal age in your jurisdiction. This project only generates configuration text; it hosts no media.\n"
	if _, err := gen.WriteTextIfChanged(filepath.Join(outDir, "18plus", "README.md"), notice); err != nil {
		return err
	}
	adultNotice := "# Restricted content (adult)\n\nThis directory contains explicit adult source indexes kept separate from 18+ and general lists. By accessing it you confirm that you are of legal age in your jurisdiction. This project only generates configuration text; it hosts no media.\n"
	if _, err := gen.WriteTextIfChanged(filepath.Join(outDir, "adult", "README.md"), adultNotice); err != nil {
		return err
	}
	return writeCategories(outDir, owner, repo, branch, rep, lives)
}

// writeBucket renders every published file of one bucket (general/18+/adult,
// full/lite) from one verified report so all artifacts describe the same set.
func writeBucket(outDir, urlPrefix, owner, repo, branch string, rep *model.Report, sites []model.Site, lives []model.Live, kind gen.Bucket, indexName, multiTitle string) error {
	arts := gen.BuildArtifacts(sites, lives, kind != gen.BucketGeneral, rep.UpdatedAt)
	for name, v := range arts {
		if _, err := gen.WriteJSONIfChanged(filepath.Join(outDir, name), v); err != nil {
			return err
		}
	}
	// Drop obsolete alias files left by older versions so the directory stays clean.
	for _, old := range []string{"echotv.json", "kvideo.json", "ouonnkitv.json"} {
		if err := os.Remove(filepath.Join(outDir, old)); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	// Base58 subscription of the MoonTV config (same bytes as moontv.json).
	if data, err := gen.MarshalJSON(arts["moontv.json"]); err == nil {
		if _, err := gen.WriteTextIfChanged(filepath.Join(outDir, "base58", "moontv.txt"), gen.Base58Encode(data)); err != nil {
			return err
		}
	} else {
		return err
	}
	if _, err := gen.WriteTextIfChanged(filepath.Join(outDir, "sources.txt"), gen.TXT(sites, lives)); err != nil {
		return err
	}
	mirrors := mirror.List(owner, repo, branch, urlPrefix+"tvbox.json")
	var multi strings.Builder
	multi.WriteString(multiTitle)
	stamp := strings.TrimSuffix(strings.ReplaceAll(rep.UpdatedAt, "T", " "), "Z")
	multi.WriteString("# Updated " + stamp + " UTC\n")
	for _, m := range mirrors {
		name := strings.NewReplacer(",", "-", "\n", " ").Replace(m.Name)
		multi.WriteString(name + "," + m.URL + "\n")
	}
	if _, err := gen.WriteTextIfChanged(filepath.Join(outDir, "tvbox.txt"), multi.String()); err != nil {
		return err
	}
	if _, err := gen.WriteJSONIfChanged(filepath.Join(outDir, "healthy.json"), gen.Healthy(rep, rep.UpdatedAt, sites)); err != nil {
		return err
	}

	files := []struct{ file, kind string }{
		{"tvbox.json", "config"},
		{"moontv.json", "config"},
		{"libretv.json", "config"},
		{"list.json", "config"},
		{"base58/moontv.txt", "data"},
		{"sources.txt", "text"},
		{"tvbox.txt", "text"},
		{"healthy.json", "data"},
	}
	groups := make([]model.MirrorGroup, 0, len(files)+1)
	for _, f := range files {
		groups = append(groups, mirror.Group(owner, repo, branch, urlPrefix+f.file, gen.Labels[f.file], f.kind))
	}
	// Live playlists are external direct URLs; expose them in mirror.json too.
	var liveMirrors []model.Mirror
	for _, l := range lives {
		if l.Enabled && strings.TrimSpace(l.URL) != "" {
			liveMirrors = append(liveMirrors, model.Mirror{Name: l.Name, URL: l.URL, Kind: "external"})
		}
	}
	if len(liveMirrors) > 0 {
		groups = append(groups, model.MirrorGroup{
			File:    "live",
			Label:   "Live TV (external)",
			Kind:    "live",
			Primary: liveMirrors[0].URL,
			Mirrors: liveMirrors,
		})
	}
	mf := &model.MirrorFile{UpdatedAt: rep.UpdatedAt, Files: groups}
	if _, err := gen.WriteJSONIfChanged(filepath.Join(outDir, "mirror.json"), mf); err != nil {
		return err
	}
	_, err := gen.WriteJSONIfChanged(filepath.Join(outDir, "index.json"), mirror.Index(owner, repo, branch, urlPrefix+"tvbox.json", rep.UpdatedAt, indexName))
	return err
}

// writeCategories writes one TVBox config per non-restricted group under
// api/categories/ plus its index.json.
func writeCategories(outDir, owner, repo, branch string, rep *model.Report, lives []model.Live) error {
	catDir := filepath.Join(outDir, "categories")
	// Generated directory: remove stale group files from earlier runs.
	if err := os.RemoveAll(catDir); err != nil {
		return err
	}
	index := &model.CategoryIndex{UpdatedAt: rep.UpdatedAt}
	for _, group := range groupOrder() {
		sites := gen.GroupSites(rep, group)
		if len(sites) == 0 {
			continue
		}
		slug := gen.CategorySlug(group)
		file := "categories/" + slug + ".json"
		if err := gen.WriteJSON(filepath.Join(catDir, slug+".json"), gen.TVBox(sites, lives)); err != nil {
			return err
		}
		index.Categories = append(index.Categories, model.CategoryEntry{
			Group: group,
			Name:  gen.CategoryEnglish[group],
			Slug:  slug,
			File:  file,
			Count: len(sites),
		})
	}
	return gen.WriteJSON(filepath.Join(catDir, "index.json"), index)
}

func groupOrder() []string {
	preferred := []string{"综合", "影视", "动漫", "综艺", "短剧", "纪录片", "少儿", "体育", "资讯", "4K", "其他"}
	seen := map[string]bool{}
	out := make([]string, 0, len(preferred))
	for _, g := range preferred {
		if gen.ValidGroup(g) && !gen.IsRestrictedGroup(g) {
			out = append(out, g)
			seen[g] = true
		}
	}
	rest := gen.AllowedGroupsList()
	sort.Strings(rest)
	for _, g := range rest {
		if !seen[g] && !gen.IsRestrictedGroup(g) {
			out = append(out, g)
		}
	}
	return out
}

// writeStats appends/replaces today's snapshot and keeps 90 days max.
func writeStats(path string, rep *model.Report) error {
	var hist model.StatsHistory
	_ = gen.ReadJSON(path, &hist)
	if hist.Version == 0 {
		hist.Version = 1
	}
	point := model.StatPoint{
		Date:         rep.UpdatedAt,
		UpdatedAt:    rep.UpdatedAt,
		Total:        rep.Total,
		Alive:        rep.Alive,
		Unverified:   rep.Unverified,
		Dead:         rep.Dead,
		GeneralSites: len(gen.SitesOf(rep)),
		R18Sites:     len(gen.R18SitesOf(rep)),
		AdultSites:   len(gen.AdultSitesOf(rep)),
		FeedsTotal:   len(rep.Feeds),
		LiveTotal:    len(rep.Live),
	}
	if len(point.Date) >= 10 {
		point.Date = point.Date[:10]
	}
	latSum, latN := 0, 0
	for _, s := range rep.Sources {
		if s.Enabled && s.State == "ok" && s.LatencyMs > 0 {
			latSum += s.LatencyMs
			latN++
		}
	}
	if latN > 0 {
		point.AvgLatencyMs = latSum / latN
	}
	for _, f := range rep.Feeds {
		if f.LastError == "" && f.Count > 0 {
			point.FeedsOK++
		}
	}
	for _, l := range rep.Live {
		if l.OK {
			point.LiveOK++
		}
	}
	replaced := false
	for i := range hist.Points {
		if hist.Points[i].Date == point.Date {
			hist.Points[i] = point
			replaced = true
			break
		}
	}
	if !replaced {
		hist.Points = append(hist.Points, point)
	}
	if len(hist.Points) > 90 {
		hist.Points = hist.Points[len(hist.Points)-90:]
	}
	_, err := gen.WriteJSONIfChanged(path, hist)
	return err
}

// notifyWebhook reports a sudden drop in verified sources when the optional
// TVBOX_WEBHOOK_URL secret/environment variable is configured.
func notifyWebhook(rep *model.Report, prev *model.Report, hasPrev bool) {
	url := strings.TrimSpace(os.Getenv("TVBOX_WEBHOOK_URL"))
	if url == "" || !hasPrev || prev.Alive == 0 {
		return
	}
	dropped := rep.Alive < prev.Alive && float64(rep.Alive) < float64(prev.Alive)*0.8
	if !dropped {
		return
	}
	text := fmt.Sprintf("[TVbox-Configs] verified sources dropped: %d -> %d (total %d, mode %s)", prev.Alive, rep.Alive, rep.Total, rep.Mode)
	payload := map[string]any{
		"msg_type": "text",
		"content":  map[string]string{"text": text},
		"text":     text,
	}
	data, _ := json.Marshal(payload)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		fmt.Printf("warn: webhook: %v\n", err)
		return
	}
	req.Header.Set("Content-Type", "application/json")
	client := safehttp.NewClient(8*time.Second, false, false)
	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("warn: webhook: %v\n", err)
		return
	}
	io.Copy(io.Discard, io.LimitReader(resp.Body, 32<<10))
	resp.Body.Close()
	fmt.Printf("webhook notified: %s\n", text)
}

// printReport renders a concise human summary of api/status.json.
func printReport(path string) error {
	var rep model.Report
	if err := gen.ReadJSON(path, &rep); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	fmt.Printf("TVbox-Configs status (%s, mode=%s)\n", rep.UpdatedAt, rep.Mode)
	fmt.Printf("sources: total=%d alive=%d unverified=%d dead=%d\n", rep.Total, rep.Alive, rep.Unverified, rep.Dead)
	fmt.Printf("general sites=%d, 18+ sites=%d, adult sites=%d\n", countSites(rep, gen.BucketGeneral), countSites(rep, gen.BucketR18), countSites(rep, gen.BucketAdult))
	fmt.Printf("deep check: last=%s next=%s\n", rep.DeepCheckedAt, rep.NextDeepAt)
	feedsOK := 0
	for _, f := range rep.Feeds {
		if f.LastError == "" && f.Count > 0 {
			feedsOK++
		}
	}
	fmt.Printf("feeds: %d/%d ok, live: ", feedsOK, len(rep.Feeds))
	liveOK := 0
	for _, l := range rep.Live {
		if l.OK {
			liveOK++
		}
	}
	fmt.Printf("%d/%d ok, mirrors measured=%d\n", liveOK, len(rep.Live), len(rep.MirrorRoutes))
	fmt.Println("top sources by priority:")
	ranked := make([]model.Status, 0, len(rep.Sources))
	for _, s := range rep.Sources {
		if s.Enabled && s.State == "ok" && s.Priority > 0 {
			ranked = append(ranked, s)
		}
	}
	sort.Slice(ranked, func(i, j int) bool { return ranked[i].Priority < ranked[j].Priority })
	for i, s := range ranked {
		if i >= 10 {
			break
		}
		fmt.Printf("  #%d %s [%s] score=%.1f rate=%.2f latency=%dms %s\n", s.Priority, s.Name, s.Group, s.Score, s.SuccessRate, s.LatencyMs, s.API)
	}
	return nil
}

func countSites(rep model.Report, bucket gen.Bucket) int {
	n := 0
	for _, s := range rep.Sources {
		if s.Enabled && s.State == "ok" && !s.Blacklisted && gen.BucketOf(s.Group) == bucket {
			n++
		}
	}
	return n
}

// explainSource prints the stored status (and a live probe) for one source.
func explainSource(path, query string) error {
	var rep model.Report
	if err := gen.ReadJSON(path, &rep); err != nil {
		return fmt.Errorf("read %s: %w", path, err)
	}
	key := gen.NormalizeAPI(query)
	for _, s := range rep.Sources {
		if s.ID == query || s.API == query || gen.NormalizeAPI(s.API) == key || strings.EqualFold(s.Name, query) {
			fmt.Printf("%s [%s] state=%s reason=%s latency=%dms searchable=%v vods=%d\n",
				s.Name, s.Group, s.State, s.Reason, s.LatencyMs, s.Searchable, s.Vods)
			fmt.Printf("score=%.1f success_rate=%.2f priority=%d streak=%d whitelisted=%v blacklisted=%v\n",
				s.Score, s.SuccessRate, s.Priority, s.Streak, s.Whitelisted, s.Blacklisted)
			fmt.Printf("api=%s\nchecked_at=%s first_seen=%s last_ok_at=%s\n", s.API, s.CheckedAt, s.FirstSeen, s.LastOKAt)
			if len(s.Aliases) > 0 {
				fmt.Printf("aliases=%s\n", strings.Join(s.Aliases, ", "))
			}
			if s.State != "ok" && s.API != "" {
				r := probe.Verify(probe.NewClient(8*time.Second), s.API, time.Time{})
				fmt.Printf("live probe: state=%s reason=%s latency=%dms vods=%d\n", r.State, r.Reason, r.LatencyMs, r.Vods)
			}
			return nil
		}
	}
	if strings.HasPrefix(query, "http://") || strings.HasPrefix(query, "https://") {
		r := probe.Verify(probe.NewClient(8*time.Second), query, time.Time{})
		fmt.Printf("not in status; live probe: state=%s reason=%s latency=%dms vods=%d\n", r.State, r.Reason, r.LatencyMs, r.Vods)
		return nil
	}
	return fmt.Errorf("no source matched %q", query)
}

// importSources parses a local list file and merges it into sources.json.
func importSources(sourcesPath, file string) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("read %s: %w", file, err)
	}
	items := feed.Parse(data)
	if len(items) == 0 {
		return fmt.Errorf("no sources parsed from %s", file)
	}
	var sf model.SourceFile
	if err := gen.ReadJSON(sourcesPath, &sf); err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("read %s: %w", sourcesPath, err)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	for i := range items {
		items[i].Origin = "manual"
		items[i].Enabled = true
		items[i].AddedAt = now
	}
	merged, dup := gen.Dedupe(append(sf.Sources, items...))
	sf.Sources = merged
	if sf.Version == 0 {
		sf.Version = 1
	}
	if err := gen.WriteJSON(sourcesPath, sf); err != nil {
		return err
	}
	fmt.Printf("imported %d entries from %s (%d duplicates merged), %d total\n", len(items), file, dup, len(merged))
	return nil
}
