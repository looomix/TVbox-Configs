package model

// Source is one editable video source entry stored in sources/sources.json.
type Source struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	API     string `json:"api"`
	Group   string `json:"group"`
	Note    string `json:"note,omitempty"`
	Enabled bool   `json:"enabled"`
	Origin  string `json:"origin,omitempty"` // manual | feed
	AddedAt string `json:"added_at,omitempty"`
	// Aliases keeps alternate URLs of the same endpoint that dedupe dropped, so
	// probing can fail over when the primary URL stops working.
	Aliases []string `json:"aliases,omitempty"`
}

type SourceFile struct {
	Version   int      `json:"version"`
	Sources   []Source `json:"sources"`
	UpdatedAt string   `json:"updated_at,omitempty"`
	// Removed keeps user deletions alive: feeds must never re-add these keys.
	Removed []string `json:"removed,omitempty"`
}

// OverrideFile is the hand-maintained contribution entry in sources/overrides.json.
// It lets contributors add, rename, re-group, disable, block, pin or whitelist
// sources without touching the generated sources/sources.json file.
type OverrideFile struct {
	Version     int           `json:"version"`
	Blocked     []string      `json:"blocked,omitempty"`
	Whitelisted []string      `json:"whitelisted,omitempty"`
	Pinned      []string      `json:"pinned,omitempty"`
	Sources     []Source      `json:"sources,omitempty"`
	Patch       []SourcePatch `json:"patch,omitempty"`
}

// SourcePatch edits an existing source matched by normalized API.
type SourcePatch struct {
	API       string `json:"api"`
	Name      string `json:"name,omitempty"`
	Group     string `json:"group,omitempty"`
	Note      string `json:"note,omitempty"`
	Enabled   *bool  `json:"enabled,omitempty"`
	Whitelist *bool  `json:"whitelist,omitempty"`
	Pin       *bool  `json:"pin,omitempty"`
}

// GroupRule classifies a source into a group from its raw name/key/category.
type GroupRule struct {
	Group      string   `json:"group"`
	Keywords   []string `json:"keywords,omitempty"`
	Categories []string `json:"categories,omitempty"`
}

// GroupConfig is sources/groups.json: the editable classification rule table.
type GroupConfig struct {
	Version int         `json:"version"`
	Groups  []string    `json:"groups"`
	Rules   []GroupRule `json:"rules"`
}

// Live is one live TV playlist source from sources/live.json.
type Live struct {
	Key     string `json:"key,omitempty"`
	Name    string `json:"name"`
	URL     string `json:"url"`
	UA      string `json:"ua,omitempty"`
	EPG     string `json:"epg,omitempty"`
	Logo    string `json:"logo,omitempty"`
	Enabled bool   `json:"enabled"`
}

type LiveFile struct {
	Version int    `json:"version"`
	Lives   []Live `json:"lives"`
}

// Check is one point of history for a source. Limited marks a neutral
// (unverified/network) observation: it never counts towards the dead streak.
type Check struct {
	T       string `json:"t"`
	OK      bool   `json:"ok"`
	Limited bool   `json:"limited,omitempty"`
	Ms      int    `json:"ms"`
}

// Status is the per-source health record written to api/status.json.
type Status struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	API           string             `json:"api"`
	Group         string             `json:"group"`
	Note          string             `json:"note,omitempty"`
	Origin        string             `json:"origin,omitempty"`
	Enabled       bool               `json:"enabled"`
	State         string             `json:"state"`            // ok | limited | down | off
	Reason        string             `json:"reason,omitempty"` // why it is not ok, machine readable
	LatencyMs     int                `json:"latency_ms"`
	Searchable    bool               `json:"searchable"`
	Vods          int                `json:"vods"`
	Playable      bool               `json:"playable,omitempty"`
	PlayChecked   bool               `json:"play_checked,omitempty"`
	PlayURL       string             `json:"play_url,omitempty"`
	Tags          []string           `json:"tags,omitempty"`
	Region        string             `json:"region,omitempty"`
	CheckedAt     string             `json:"checked_at"`
	DuplicateOf   string             `json:"duplicate_of,omitempty"`
	BlacklistNote string             `json:"blacklist_note,omitempty"`
	ScoreParts    map[string]float64 `json:"score_breakdown,omitempty"`

	// Streak counts consecutive failed (down) checks ending at CheckedAt.
	// Limited observations interrupt a failure run without counting as death.
	Streak  int     `json:"streak"`
	History []Check `json:"history,omitempty"`

	// Health metrics computed from History (the last 30 checks).
	SuccessRate float64  `json:"success_rate"`
	Score       float64  `json:"score"`
	Priority    int      `json:"priority"`
	Whitelisted bool     `json:"whitelisted,omitempty"`
	Pinned      bool     `json:"pinned,omitempty"`
	Blacklisted bool     `json:"blacklisted,omitempty"`
	FirstSeen   string   `json:"first_seen,omitempty"`
	LastOKAt    string   `json:"last_ok_at,omitempty"`
	Aliases     []string `json:"aliases,omitempty"`
}

// FeedStatus records the health of one upstream feed for api/status.json.
type FeedStatus struct {
	Name        string `json:"name"`
	URL         string `json:"url"`
	Group       string `json:"group,omitempty"`
	LastOKAt    string `json:"last_ok_at,omitempty"`
	LastError   string `json:"last_error,omitempty"`
	Count       int    `json:"count"`
	DurationMs  int64  `json:"duration_ms"`
	Stale       bool   `json:"stale,omitempty"`
	CheckedAt   string `json:"checked_at,omitempty"`
	Status      string `json:"status,omitempty"` // ok | error | budget | quarantined
	FailedRuns  int    `json:"failed_runs,omitempty"`
	Quarantined bool   `json:"quarantined,omitempty"`
	Persistent  bool   `json:"persistent,omitempty"`
}

// LiveStatus records one live playlist check.
type LiveStatus struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	Reason    string `json:"reason,omitempty"`
	Channels  int    `json:"channels"`
	LatencyMs int    `json:"latency_ms"`
	CheckedAt string `json:"checked_at,omitempty"`
}

// MirrorStatus records one mirror route measurement.
type MirrorStatus struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	LatencyMs int    `json:"latency_ms"`
	Reason    string `json:"reason,omitempty"`
}

// RegionSummary is the last observed health snapshot for one probe region.
type RegionSummary struct {
	Region     string `json:"region"`
	CheckedAt  string `json:"checked_at"`
	Total      int    `json:"total"`
	Alive      int    `json:"alive"`
	Unverified int    `json:"unverified"`
	Dead       int    `json:"dead"`
}

// HistoryFile keeps the rolling per-source check history split out of the
// public api/status.json so clients do not download 200KB+ of time series.
type HistoryFile struct {
	Version   int                `json:"version"`
	UpdatedAt string             `json:"updated_at"`
	Histories map[string][]Check `json:"histories"`
}

// ChangeSummary is api/changes.json: what changed since the previous publish.
type ChangeSummary struct {
	UpdatedAt string   `json:"updated_at"`
	Added     []string `json:"added,omitempty"`
	Recovered []string `json:"recovered,omitempty"`
	Dropped   []string `json:"dropped,omitempty"`
	Removed   []string `json:"removed,omitempty"`
}

// ManifestBucket describes one published bucket in api/manifest.json.
type ManifestBucket struct {
	Name       string `json:"name"`
	Path       string `json:"path"`
	Count      int    `json:"count"`
	Lite       bool   `json:"lite,omitempty"`
	Restricted bool   `json:"restricted,omitempty"`
	ConfigURL  string `json:"config_url,omitempty"`
}

// ManifestFile describes one published file and its checksum.
type ManifestFile struct {
	Path   string `json:"path"`
	Kind   string `json:"kind"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
}

// Manifest is api/manifest.json: the single machine-readable entry point.
type Manifest struct {
	Version      string           `json:"version"`
	Generator    string           `json:"generator"`
	UpdatedAt    string           `json:"updated_at"`
	Region       string           `json:"region,omitempty"`
	Total        int              `json:"total"`
	Alive        int              `json:"alive"`
	Unverified   int              `json:"unverified"`
	Dead         int              `json:"dead"`
	Deduped      int              `json:"deduped,omitempty"`
	CloneDeduped int              `json:"clone_deduped,omitempty"`
	Buckets      []ManifestBucket `json:"buckets"`
	Files        []ManifestFile   `json:"files"`
	LiveSources  int              `json:"live_sources"`
	LiveOK       int              `json:"live_ok"`
	FeedsOK      int              `json:"feeds_ok"`
	FeedsTotal   int              `json:"feeds_total"`
	NextUpdateAt string           `json:"next_update_at,omitempty"`
	NextDeepAt   string           `json:"next_deep_at,omitempty"`
}

// Report is the whole api/status.json document.
type Report struct {
	UpdatedAt         string                   `json:"updated_at"`
	NextUpdateAt      string                   `json:"next_update_at"`
	IntervalHours     int                      `json:"interval_hours"`
	Mode              string                   `json:"mode,omitempty"`
	Region            string                   `json:"region,omitempty"`
	Regions           map[string]RegionSummary `json:"regions,omitempty"`
	DeepCheckedAt     string                   `json:"deep_checked_at,omitempty"`
	DeepIntervalHours int                      `json:"deep_interval_hours,omitempty"`
	NextDeepAt        string                   `json:"next_deep_at,omitempty"`
	Total             int                      `json:"total"`
	Alive             int                      `json:"alive"`
	Unverified        int                      `json:"unverified"`
	Dead              int                      `json:"dead"`
	FromFeed          int                      `json:"from_feed"`
	Deduped           int                      `json:"deduped"`
	CloneDeduped      int                      `json:"clone_deduped,omitempty"`
	DurationMs        int64                    `json:"duration_ms"`
	Feeds             []FeedStatus             `json:"feeds,omitempty"`
	Live              []LiveStatus             `json:"live,omitempty"`
	MirrorRoutes      []MirrorStatus           `json:"mirror_routes,omitempty"`
	Sources           []Status                 `json:"sources"`
}

// StatPoint is one per-run snapshot stored in api/stats.json.
type StatPoint struct {
	Date         string `json:"date"`
	UpdatedAt    string `json:"updated_at"`
	Total        int    `json:"total"`
	Alive        int    `json:"alive"`
	Unverified   int    `json:"unverified"`
	Dead         int    `json:"dead"`
	GeneralSites int    `json:"general_sites"`
	R18Sites     int    `json:"r18_sites"`
	AdultSites   int    `json:"adult_sites"`
	AvgLatencyMs int    `json:"avg_latency_ms"`
	FeedsOK      int    `json:"feeds_ok"`
	FeedsTotal   int    `json:"feeds_total"`
	LiveOK       int    `json:"live_ok"`
	LiveTotal    int    `json:"live_total"`
}

type StatsHistory struct {
	Version int         `json:"version"`
	Points  []StatPoint `json:"points"`
}

// Site is one TVBox site entry.
type Site struct {
	Key         string   `json:"key"`
	Name        string   `json:"name"`
	Type        int      `json:"type"`
	API         string   `json:"api"`
	Searchable  int      `json:"searchable"`
	QuickSearch int      `json:"quickSearch"`
	Filterable  int      `json:"filterable"`
	Ext         string   `json:"ext"`
	Group       string   `json:"group"`
	Tags        []string `json:"tags,omitempty"`
}

// TVBoxLive is one entry of the TVBox lives array.
type TVBoxLive struct {
	Group string `json:"group"`
	Name  string `json:"name"`
	Type  int    `json:"type"` // 0 = txt playlist, 1 = m3u
	URL   string `json:"url"`
	UA    string `json:"ua"`
	EPG   string `json:"epg"`
	Logo  string `json:"logo"`
}

// TVBox is a single-repository config consumable by TVBox / TVBox-like clients.
type TVBox struct {
	Spider  string      `json:"spider"`
	Sites   []Site      `json:"sites"`
	Lives   []TVBoxLive `json:"lives"`
	Parses  []any       `json:"parses"`
	Flags   []string    `json:"flags"`
	Version string      `json:"version"`
}

// ProbeResult is the single-source result written by the probe command.
type ProbeResult struct {
	URL       string `json:"url"`
	State     string `json:"state"`
	Reason    string `json:"reason,omitempty"`
	Vods      int    `json:"vods"`
	LatencyMs int    `json:"latency_ms"`
	CheckedAt string `json:"checked_at"`
}

type Mirror struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Kind string `json:"kind"` // primary | backup | proxy | external
}

type MirrorFile struct {
	UpdatedAt string        `json:"updated_at"`
	Files     []MirrorGroup `json:"files"`
}

type IndexEntry struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Index struct {
	Name      string       `json:"name"`
	UpdatedAt string       `json:"updated_at,omitempty"`
	Urls      []IndexEntry `json:"urls"`
}

// Feed is one remote source list that is merged into sources/sources.json.
// Group, when set to "18+" or "成人", pins every CMS endpoint parsed from that
// feed to the restricted bucket instead of leaving it to keyword guessing.
type Feed struct {
	Name       string `json:"name"`
	URL        string `json:"url"`
	Group      string `json:"group,omitempty"`
	Enabled    bool   `json:"enabled"`
	Persistent bool   `json:"persistent,omitempty"`
}

type FeedFile struct {
	Version int    `json:"version"`
	Feeds   []Feed `json:"feeds"`
}

// MoonSite is one entry of the MoonTV / LunaTV api_site object.
type MoonSite struct {
	Name   string `json:"name"`
	API    string `json:"api"`
	Detail string `json:"detail,omitempty"`
}

// MoonLive is one entry of the LunaTV lives object.
type MoonLive struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	UA   string `json:"ua,omitempty"`
	EPG  string `json:"epg,omitempty"`
}

// MoonConfig is the MoonTV/LunaTV config.json shape.
type MoonConfig struct {
	CacheTime int                 `json:"cache_time"`
	APISite   map[string]MoonSite `json:"api_site"`
	Lives     map[string]MoonLive `json:"lives,omitempty"`
}

// LibreSource is one entry of the LibreTV-SourceList format.
type LibreSource struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Detail  string `json:"detail,omitempty"`
	IsAdult bool   `json:"isAdult"`
}

// LibreLive is one liveSources entry of the LibreTV format.
type LibreLive struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// LibreTVConfig is the LibreTV-SourceList payload (points + liveSources).
type LibreTVConfig struct {
	Name         string        `json:"name"`
	Version      int           `json:"version"`
	SnapshotDate string        `json:"snapshotDate"`
	PreparedDate string        `json:"preparedDate"`
	Sources      []LibreSource `json:"sources"`
	LiveSources  []LibreLive   `json:"liveSources"`
}

// MirrorGroup lists the mirrors of one published artifact.
type MirrorGroup struct {
	File    string   `json:"file"`
	Label   string   `json:"label"`
	Kind    string   `json:"kind"` // config | text | data | live
	Primary string   `json:"primary"`
	Mirrors []Mirror `json:"mirrors"`
}

// HealthySite is one verified entry of api/healthy.json.
type HealthySite struct {
	Name           string             `json:"name"`
	API            string             `json:"api"`
	Group          string             `json:"group"`
	LatencyMs      int                `json:"latency_ms"`
	Vods           int                `json:"vods"`
	Searchable     bool               `json:"searchable"`
	Playable       bool               `json:"playable,omitempty"`
	Tags           []string           `json:"tags,omitempty"`
	Score          float64            `json:"score,omitempty"`
	Priority       int                `json:"priority,omitempty"`
	SuccessRate    float64            `json:"success_rate,omitempty"`
	Whitelisted    bool               `json:"whitelisted,omitempty"`
	Pinned         bool               `json:"pinned,omitempty"`
	ScoreBreakdown map[string]float64 `json:"score_breakdown,omitempty"`
}

// Healthy is api/healthy.json: a compact machine readable list of verified
// sources for scripts and self-hosted dashboards.
type Healthy struct {
	UpdatedAt string        `json:"updated_at"`
	Total     int           `json:"total"`
	Sites     []HealthySite `json:"sites"`
}

// CategoryIndex is api/categories/index.json.
type CategoryIndex struct {
	UpdatedAt  string          `json:"updated_at"`
	Categories []CategoryEntry `json:"categories"`
}

type CategoryEntry struct {
	Group string `json:"group"`
	Name  string `json:"name,omitempty"` // English display name
	Slug  string `json:"slug,omitempty"`
	File  string `json:"file"`
	Count int    `json:"count"`
}
