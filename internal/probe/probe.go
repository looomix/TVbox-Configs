// Package probe decides whether a video CMS endpoint answers with a real vod
// list.
//
// The verdict is deliberately conservative, because a probe host and a user are
// rarely on the same network: a station reachable from a home connection in
// China is often slow, geo-restricted or behind a broken certificate when
// reached from a cloud runner abroad. Judging such a station "dead" is wrong.
//
// Rules:
//
//	ok      – a valid list with playable links was returned.
//	limited – the host answered but not with a usable list (anti-bot page,
//	          wrong parameters, empty result, XML/JSON mismatch). Presence of
//	          the host is proven, usability is not, so it stays unverified.
//	down    – the station explicitly refuses to serve the endpoint: HTTP
//	          404/410 or a repeated 5xx.
//	off     – the source is disabled by the user.
//
// Network-layer failures (DNS, TLS handshake, timeout, connection reset) are
// never reported as down: they describe the path between the probe and the
// station, not the station itself. They become limited with a reason code.
package probe

import (
	"context"
	"crypto/sha1"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/looomix/tvbox-configs/internal/model"
	"github.com/looomix/tvbox-configs/internal/safehttp"
)

// allowLoopback is flipped on only by unit tests that use httptest servers on
// 127.0.0.1. Production code never reaches loopback/private addresses.
var allowLoopback = false

const (
	ua      = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0 Safari/537.36"
	maxBody = 2 << 20
	// perSourceCap bounds one endpoint so a handful of slow candidates can
	// never eat the whole run budget.
	perSourceCap = 45 * time.Second
)

// Reason codes are machine readable and printed by `tvboxgen -why` as a hint.
const (
	ReasonBadURL    = "bad_url"
	ReasonNotAPI    = "not_api"     // answered, but not a vod api
	ReasonEmpty     = "empty"       // valid api, no entries
	ReasonNoPlay    = "no_playable" // entries without playable links
	ReasonForbidden = "forbidden"   // 403/429: anti-bot or rate limit
	ReasonNotFound  = "http_404"    // 404/410: endpoint does not exist
	ReasonServer    = "http_5xx"    // server error
	ReasonTimeout   = "timeout"
	ReasonDNS       = "dns"
	ReasonTLS       = "tls"
	ReasonConn      = "conn"
	ReasonBudget    = "budget"        // run budget ran out before a verdict
	ReasonPlayback  = "playback_dead" // media link returned 404/410
)

// playbackCheck controls the optional sample playback probe. It is turned on by
// the CLI (-verify-playback) and kept off by unit tests that only serve lists.
var playbackCheck = false

// SetPlaybackCheck enables or disables sample playback verification.
func SetPlaybackCheck(on bool) { playbackCheck = on }

// PlaybackTimeout caps one media sample request.
const PlaybackTimeout = 4 * time.Second

// searchKeywords are mainstream titles most indexes carry. The keyword query is
// what proves a station supports search, so they must stay Chinese: an English
// title would be treated as an unknown string and return nothing. A second
// title is tried only when the first one yields nothing, which removes the
// false "not searchable" verdict of a station that simply lacks one show.
var searchKeywords = []string{"庆余年", "流浪地球"}

// Result is the verdict of one endpoint.
type Result struct {
	State       string // ok | limited | down | off
	LatencyMs   int
	Vods        int
	Searchable  bool
	Reason      string // empty when ok
	Playable    bool
	PlayChecked bool
	PlayURL     string
	Tags        []string
	Fingerprint string
}

// NewClient builds one reusable, SSRF-guarded http client for probing.
func NewClient(timeout time.Duration) *http.Client {
	return safehttp.NewClient(timeout, false, allowLoopback)
}

// SetAllowLoopback is a test helper so httptest servers on 127.0.0.1 can be
// probed; production code keeps the SSRF guard enabled.
func SetAllowLoopback(on bool) { allowLoopback = on }

// plainClient clones c with certificate verification disabled, used as a second
// chance when the TLS handshake fails for a certificate reason. It preserves
// the guarded dialer so the fallback cannot bypass the SSRF check.
func plainClient(c *http.Client) *http.Client {
	tr, ok := c.Transport.(*http.Transport)
	if !ok || tr == nil {
		return safehttp.NewClient(c.Timeout, true, allowLoopback)
	}
	clone := tr.Clone()
	clone.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} // #nosec G402 -- see safehttp.NewTransport
	return &http.Client{Timeout: c.Timeout, Transport: clone, CheckRedirect: c.CheckRedirect}
}

type item struct {
	Name     string `json:"vod_name"`
	Play     string `json:"vod_play_url"`
	Down     string `json:"vod_down_url"`
	URL      string `json:"vod_url"`
	TypeName string `json:"type_name"`
}

type payload struct {
	List []item `json:"list"`
	Data struct {
		List []item `json:"list"`
	} `json:"data"`
}

// xmlVideo is one <video> node of the Apple CMS XML output.
type xmlVideo struct {
	Name     string   `xml:"name"`
	TypeName string   `xml:"type_name"`
	Play     string   `xml:"play_url"`
	DDs      []string `xml:"dl>dd"`
}

// outcome is the internal, more granular result used while probing. It keeps
// the difference between "refused", "wrong content" and "unreachable" so the
// final verdict never collapses them into a single "dead".
type outcome struct {
	kind        string // ok | limited | notfound | server | unreachable
	reason      string
	rank        int
	vods        int
	ms          int
	search      uint8 // 1 = keyword search worked
	playLinks   []string
	tags        []string
	fingerprint string
}

func (o outcome) better(than outcome) bool { return o.rank > than.rank }

func join(api, query string) string {
	sep := "?"
	if strings.Contains(api, "?") {
		sep = "&"
	}
	return api + sep + query
}

// variants lists the request shapes worth trying for one endpoint, most likely
// first. Many CMS deployments accept only a subset of them (search disabled,
// videolist only, xml by default), so trying several is what stops a healthy
// station from being called dead.
//
// The keyword query is tried first on purpose: a station that answers it really
// does support search, which is what the published "searchable" flag claims. A
// listing-only station falls through to the plain shapes and is reported as not
// searchable instead of every site being advertised as searchable.
func variants(api string) []string {
	base := strings.TrimSpace(api)
	if base == "" {
		return nil
	}
	u, err := url.Parse(base)
	if err != nil || u.Host == "" {
		return []string{base}
	}
	// Drop parameters that only make sense for one probe shape; they are added
	// again per variant. The path stays untouched.
	q := u.Query()
	for _, k := range []string{"wd", "ac", "pg", "pagesize", "at"} {
		q.Del(k)
	}
	clean := *u
	clean.RawQuery = q.Encode()
	base = strings.TrimRight(clean.String(), "/")

	out := make([]string, 0, len(searchKeywords)+3)
	for _, kw := range searchKeywords {
		out = append(out, join(base, "wd="+url.QueryEscape(kw)+"&ac=detail"))
	}
	out = append(out,
		join(base, "ac=detail&pg=1"),
		join(base, "ac=videolist&pg=1"),
		join(base, "ac=detail&pg=1&at=json"),
		base,
	)
	return dedupeStrings(out)
}

// candidates resolves the request shapes for one configured API value. Proxy
// style endpoints (…?url=<real api>) must receive the parameters inside the
// url= target, otherwise every request hits the proxy and never the station.
func candidates(api string) []string {
	base := strings.TrimSpace(api)
	if base == "" {
		return nil
	}
	u, err := url.Parse(base)
	if err != nil {
		return variants(base)
	}
	inner := strings.TrimSpace(u.Query().Get("url"))
	if inner == "" {
		return variants(base)
	}
	var out []string
	for _, v := range variants(inner) {
		q := u.Query()
		q.Set("url", v)
		nu := *u
		nu.RawQuery = q.Encode()
		out = append(out, nu.String())
	}
	if len(out) == 0 {
		return []string{base}
	}
	return dedupeStrings(out)
}

// isKeyword reports whether target carries the keyword-search request. A proxy
// endpoint keeps the parameters inside its url= value, so wd arrives
// percent-encoded and a plain substring check on the raw url would miss it.
func isKeyword(target string) bool {
	if strings.Contains(target, "wd=") {
		return true
	}
	u, err := url.Parse(target)
	if err != nil {
		return false
	}
	return strings.Contains(u.Query().Get("url"), "wd=")
}

func dedupeStrings(in []string) []string {
	seen := make(map[string]bool, len(in))
	out := make([]string, 0, len(in))
	for _, s := range in {
		if s == "" || seen[s] {
			continue
		}
		seen[s] = true
		out = append(out, s)
	}
	return out
}

func isCertError(err error) bool {
	if err == nil {
		return false
	}
	var certErr *tls.CertificateVerificationError
	if errors.As(err, &certErr) {
		return true
	}
	s := strings.ToLower(err.Error())
	return strings.Contains(s, "x509:") ||
		strings.Contains(s, "certificate is not valid") ||
		strings.Contains(s, "certificate signed by unknown authority") ||
		strings.Contains(s, "certificate has expired")
}

// netOutcome classifies a transport error. None of these are reported as dead.
func netOutcome(err error) outcome {
	if err != nil {
		low := strings.ToLower(err.Error())
		if strings.Contains(low, "blocked address") ||
			strings.Contains(low, "unsupported scheme") ||
			strings.Contains(low, "missing host") ||
			strings.Contains(low, "no such host") && strings.Contains(low, "invalid") {
			return outcome{kind: "limited", reason: ReasonBadURL, rank: 4}
		}
	}
	if isCertError(err) {
		return outcome{kind: "unreachable", reason: ReasonTLS, rank: 1, ms: 0}
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return outcome{kind: "unreachable", reason: ReasonDNS, rank: 1, ms: 0}
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return outcome{kind: "unreachable", reason: ReasonTimeout, rank: 1, ms: 0}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return outcome{kind: "unreachable", reason: ReasonTimeout, rank: 1, ms: 0}
	}
	s := strings.ToLower(err.Error())
	switch {
	case strings.Contains(s, "no such host"), strings.Contains(s, "server misbehaving"):
		return outcome{kind: "unreachable", reason: ReasonDNS, rank: 1, ms: 0}
	case strings.Contains(s, "timeout"), strings.Contains(s, "deadline exceeded"):
		return outcome{kind: "unreachable", reason: ReasonTimeout, rank: 1, ms: 0}
	case strings.Contains(s, "connection refused"), strings.Contains(s, "connection reset"),
		strings.Contains(s, "broken pipe"), strings.Contains(s, "unexpected eof"):
		return outcome{kind: "unreachable", reason: ReasonConn, rank: 1, ms: 0}
	}
	return outcome{kind: "unreachable", reason: ReasonConn, rank: 1, ms: 0}
}

// parseBody turns a response body into an outcome when it carries a vod list.
// It understands the JSON shape and the XML shape Apple CMS serves by default.
func parseBody(body []byte) outcome {
	text := strings.TrimSpace(strings.TrimPrefix(string(body), "\ufeff"))
	switch {
	case strings.HasPrefix(text, "{"):
		var p payload
		if err := json.Unmarshal([]byte(text), &p); err != nil {
			return outcome{kind: "limited", reason: ReasonNotAPI, rank: 4}
		}
		list := p.List
		if len(list) == 0 {
			list = p.Data.List
		}
		return judgeItems(list)
	case strings.HasPrefix(text, "<"):
		if o, ok := parseXML([]byte(text)); ok {
			return o
		}
		return outcome{kind: "limited", reason: ReasonNotAPI, rank: 4}
	}
	return outcome{kind: "limited", reason: ReasonNotAPI, rank: 4}
}

func parseXML(data []byte) (outcome, bool) {
	videos := []xmlVideo{}
	var wrapped struct {
		Videos []xmlVideo `xml:"list>video"`
	}
	if err := xml.Unmarshal(data, &wrapped); err == nil && len(wrapped.Videos) > 0 {
		videos = wrapped.Videos
	} else {
		var flat struct {
			Videos []xmlVideo `xml:"video"`
		}
		if err := xml.Unmarshal(data, &flat); err != nil || len(flat.Videos) == 0 {
			return outcome{}, false
		}
		videos = flat.Videos
	}
	list := make([]item, 0, len(videos))
	for _, v := range videos {
		play := v.Play + strings.Join(v.DDs, "#")
		list = append(list, item{Name: v.Name, TypeName: v.TypeName, Play: play})
	}
	return judgeItems(list), true
}

// extractLinks returns every http(s) URL embedded in a CMS play/download field.
// Apple CMS encodes episodes as "Episode 1$https://…#Episode 2$https://…".
func extractLinks(raw string) []string {
	raw = strings.ReplaceAll(raw, "$$$", "#")
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == '#' || r == '$' || r == ' ' || r == '\n' || r == '\r' || r == '\t'
	})
	seen := map[string]bool{}
	var out []string
	for _, f := range fields {
		f = strings.TrimSpace(f)
		low := strings.ToLower(f)
		if !strings.HasPrefix(low, "http://") && !strings.HasPrefix(low, "https://") {
			continue
		}
		if strings.ContainsAny(f, "\"'<>") {
			continue
		}
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

var tagKeywords = []struct {
	tag  string
	keys []string
}{
	{"4K", []string{"4k", "uhd", "2160", "蓝光", "超清"}},
	{"动漫", []string{"动漫", "动画", "番剧", "二次元", "anime"}},
	{"综艺", []string{"综艺", "真人秀", "variety"}},
	{"短剧", []string{"短剧", "微短剧", "short"}},
	{"少儿", []string{"少儿", "儿童", "儿歌", "kids"}},
	{"体育", []string{"体育", "足球", "篮球", "sports"}},
	{"资讯", []string{"新闻", "资讯", "news"}},
	{"纪录片", []string{"纪录片", "纪实", "探索", "documentary"}},
	{"影视", []string{"电影", "电视剧", "连续剧", "影视", "movie", "tv"}},
}

func deriveTags(list []item) []string {
	seen := map[string]bool{}
	for _, it := range list {
		hay := strings.ToLower(it.TypeName + " " + it.Name)
		for _, rule := range tagKeywords {
			if seen[rule.tag] {
				continue
			}
			for _, k := range rule.keys {
				if strings.Contains(hay, k) {
					seen[rule.tag] = true
					break
				}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for _, rule := range tagKeywords {
		if seen[rule.tag] {
			out = append(out, rule.tag)
		}
	}
	return out
}

func fingerprintItems(list []item) string {
	var parts []string
	for _, it := range list {
		n := strings.ToLower(strings.Join(strings.Fields(it.Name), " "))
		if n != "" {
			parts = append(parts, n)
		}
		if len(parts) == 3 {
			break
		}
	}
	if len(parts) == 0 {
		return ""
	}
	sum := sha1.Sum([]byte(strings.Join(parts, "|")))
	return hex.EncodeToString(sum[:6])
}

func judgeItems(list []item) outcome {
	named, playable := 0, 0
	var links []string
	for _, it := range list {
		if strings.TrimSpace(it.Name) != "" {
			named++
		}
		links = append(links, extractLinks(it.Play+" "+it.Down+" "+it.URL)...)
	}
	playable = len(links)
	if len(list) == 0 || named == 0 {
		return outcome{kind: "limited", reason: ReasonEmpty, rank: 5, vods: len(list)}
	}
	if playable == 0 {
		return outcome{kind: "limited", reason: ReasonNoPlay, rank: 5, vods: len(list)}
	}
	// search stays 0 here: only the caller knows whether this response answered
	// a keyword query or a plain listing. Setting it unconditionally made every
	// published site claim "searchable", which hides sites with search disabled.
	return outcome{
		kind:        "ok",
		rank:        6,
		vods:        len(list),
		playLinks:   links,
		tags:        deriveTags(list),
		fingerprint: fingerprintItems(list),
	}
}

// pickMediaLink prefers a direct media URL over a player web page.
func pickMediaLink(links []string) string {
	for _, l := range links {
		path := strings.ToLower(strings.SplitN(l, "?", 2)[0])
		for _, ext := range []string{".m3u8", ".mp4", ".flv", ".mkv", ".ts", ".mov"} {
			if strings.HasSuffix(path, ext) {
				return l
			}
		}
	}
	return ""
}

// checkPlayback samples one media link and confirms the server actually serves
// it. A 403/network error is inconclusive (many CDNs require a Referer), so it
// is recorded as unchecked rather than downgrading a valid catalogue.
func checkPlayback(c *http.Client, link string, deadline time.Time) (playable, checked bool, reason string) {
	if link == "" || c == nil {
		return false, false, ""
	}
	ctx := context.Background()
	var cancel context.CancelFunc
	dl := time.Now().Add(PlaybackTimeout)
	if !deadline.IsZero() && deadline.Before(dl) {
		dl = deadline
	}
	ctx, cancel = context.WithDeadline(ctx, dl)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return false, false, ReasonBadURL
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Range", "bytes=0-4095")
	req.Header.Set("Accept", "*/*")
	resp, err := c.Do(req)
	if err != nil {
		return false, false, shortReason(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone {
		return false, true, ReasonPlayback
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusPartialContent {
		return false, false, ""
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if len(body) == 0 {
		return false, true, ReasonPlayback
	}
	path := strings.ToLower(strings.SplitN(link, "?", 2)[0])
	if strings.HasSuffix(path, ".m3u8") || strings.HasPrefix(strings.TrimSpace(string(body)), "#EXTM3U") {
		if !strings.Contains(string(body), "#EXTM3U") {
			return false, true, ReasonPlayback
		}
	}
	return true, true, ""
}

func shortReason(err error) string {
	if err == nil {
		return ""
	}
	o := netOutcome(err)
	return o.reason
}

// fetchOnce performs one request. Certificate failures are retried once with
// verification disabled, because those hosts are commonly usable in practice.
func fetchOnce(c, plain *http.Client, target string, deadline time.Time) outcome {
	start := time.Now()
	ctx := context.Background()
	if !deadline.IsZero() {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, deadline)
		defer cancel()
	}
	resp, err := do(c, ctx, target)
	if err != nil && isCertError(err) && plain != nil {
		resp, err = do(plain, ctx, target)
	}
	if err != nil {
		return netOutcome(err)
	}
	defer resp.Body.Close()
	body, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	ms := int(time.Since(start).Milliseconds())
	if ms < 1 {
		// A response always means a measurable delay. 0 is reserved for "no response".
		ms = 1
	}
	if readErr != nil {
		return outcome{kind: "unreachable", reason: ReasonConn, rank: 1, ms: 0}
	}
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return outcome{kind: "notfound", reason: ReasonNotFound, rank: 2, ms: ms}
	case resp.StatusCode == http.StatusForbidden || resp.StatusCode == http.StatusTooManyRequests:
		// anti-bot or rate limiting: the station exists, we just cannot read it
		return outcome{kind: "limited", reason: ReasonForbidden, rank: 3, ms: ms}
	case resp.StatusCode >= 500:
		return outcome{kind: "server", reason: ReasonServer, rank: 2, ms: ms}
	case resp.StatusCode != http.StatusOK:
		return outcome{kind: "limited", reason: ReasonNotAPI, rank: 4, ms: ms}
	}
	o := parseBody(body)
	o.ms = ms
	if isKeyword(target) && o.kind == "ok" {
		o.search = 1
	}
	return o
}

func do(c *http.Client, ctx context.Context, target string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/json, text/plain, application/xml, text/xml, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9,en;q=0.5")
	if u, err := url.Parse(target); err == nil && u.Host != "" {
		req.Header.Set("Referer", u.Scheme+"://"+u.Host+"/")
	}
	return c.Do(req)
}

func validAPIURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u.Hostname() == "" {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	return scheme == "http" || scheme == "https"
}

// Verify decides the state of one endpoint. It tries every candidate shape and
// stops at the first usable one. A non-zero deadline stops the remaining
// requests, so a loose budget is never overshot by a single source.
func Verify(c *http.Client, api string, deadline time.Time) Result {
	return verify(c, api, deadline, 0)
}

// verifyLimit probes with at most maxCandidates request shapes (0 = all).
func verifyLimit(c *http.Client, api string, deadline time.Time, maxCandidates int) Result {
	return verify(c, api, deadline, maxCandidates)
}

func verify(c *http.Client, api string, deadline time.Time, maxCandidates int) Result {
	// An empty or malformed address is a broken record, not a refused station.
	if !validAPIURL(api) {
		return Result{State: "limited", Reason: ReasonBadURL}
	}
	start := time.Now()
	if deadline.IsZero() || deadline.After(start.Add(perSourceCap)) {
		deadline = start.Add(perSourceCap)
	}
	plain := plainClient(c)

	var best outcome
	found := false
	unreachable := 0
	serverHits := 0
	notFoundHits := 0
	cands := candidates(api)
	if maxCandidates > 0 && len(cands) > maxCandidates {
		cands = cands[:maxCandidates]
	}
	for _, target := range cands {
		if time.Now().After(deadline) {
			break
		}
		o := fetchOnce(c, plain, target, deadline)
		if !found || o.better(best) {
			best, found = o, true
		}
		if o.kind == "ok" {
			return finishResult(c, o, deadline)
		}
		if o.kind == "server" {
			serverHits++
		}
		if o.kind == "notfound" {
			notFoundHits++
		}
		// 连续的网络层失败（DNS/证书/超时）说明换请求形态也没用，确认两次
		// 后收手，把预算留给其他源。关键词请求走的是站点的搜索代码路径，
		// 慢或挂住不代表列表也取不到，所以它不参与这个计数。
		if o.kind == "unreachable" && !isKeyword(target) {
			unreachable++
			if unreachable >= 2 {
				break
			}
		} else if o.kind != "unreachable" {
			unreachable = 0
		}
	}
	if !found {
		return Result{State: "limited", Reason: ReasonBudget}
	}
	// Down is reserved for explicit refusals only: the endpoint is gone, or the
	// server fails on every shape we tried. A single 404 or 5xx among several
	// shapes is usually a gateway/CDN hiccup and must not remove the source.
	if best.kind == "notfound" {
		if notFoundHits >= 2 {
			return Result{State: "down", Reason: ReasonNotFound, LatencyMs: best.ms}
		}
		best.kind = "limited"
	}
	if best.kind == "server" {
		if serverHits >= 2 {
			return Result{State: "down", Reason: ReasonServer, LatencyMs: best.ms}
		}
		best.kind = "limited"
	}
	return finishResult(c, best, deadline)
}

func finishResult(c *http.Client, o outcome, deadline time.Time) Result {
	r := finalize(o)
	r.Tags = append([]string(nil), o.tags...)
	r.Fingerprint = o.fingerprint
	if o.kind != "ok" {
		return r
	}
	link := pickMediaLink(o.playLinks)
	if link == "" && len(o.playLinks) > 0 {
		link = o.playLinks[0]
	}
	r.PlayURL = link
	if !playbackCheck || link == "" {
		return r
	}
	ok, checked, reason := checkPlayback(c, link, deadline)
	r.PlayChecked = checked
	r.Playable = ok
	if checked && !ok && reason == ReasonPlayback {
		r.State = "limited"
		r.Reason = ReasonPlayback
	}
	return r
}

func finalize(o outcome) Result {
	r := Result{
		LatencyMs:  o.ms,
		Vods:       o.vods,
		Searchable: o.search == 1,
		Reason:     o.reason,
	}
	switch o.kind {
	case "ok":
		r.State = "ok"
	case "notfound", "server":
		r.State = "down"
	default:
		r.State = "limited"
	}
	// Without a response there is no meaningful latency.
	if o.kind == "unreachable" {
		r.LatencyMs = 0
	}
	return r
}

// hostOf groups endpoints that live behind the same hostname. An address that
// does not parse gets its own bucket, so it never serialises with anything else.
func hostOf(raw string) string {
	if u, err := url.Parse(strings.TrimSpace(raw)); err == nil && u.Hostname() != "" {
		return strings.ToLower(u.Hostname())
	}
	return raw
}

// Run probes every source in parallel. Sources still unprobed when the deadline
// passes are reported as limited, so one slow site can never stall a run.
//
// Requests are capped per host (not only globally): a subscription often holds
// many paths and mirrors of one station, and letting all workers hit it at once
// gets the run rate limited, which would then be reported as unverified.
func Run(sources []model.Source, workers int, timeout time.Duration, deadline time.Time) []Result {
	return RunMode(sources, workers, timeout, deadline, false, nil)
}

// RunMode is Run with an optional quick-check mode: sources that were ok on
// the previous run are first probed with at most three request shapes; if that
// fails (or the source was not ok before) the full verification runs so a
// transient error never demotes a healthy source. prevOK is keyed by Source.ID.
// The default 15-day workflow runs with quick=false.
func RunMode(sources []model.Source, workers int, timeout time.Duration, deadline time.Time, quick bool, prevOK map[string]bool) []Result {
	if workers < 1 {
		workers = 1
	}
	const perHost = 2
	results := make([]Result, len(sources))
	idx := make(chan int)
	wg := sync.WaitGroup{}
	var (
		hostMu sync.Mutex
		hosts  = make(map[string]chan struct{}, len(sources))
	)
	slotFor := func(api string) chan struct{} {
		h := hostOf(api)
		hostMu.Lock()
		defer hostMu.Unlock()
		ch, ok := hosts[h]
		if !ok {
			ch = make(chan struct{}, perHost)
			hosts[h] = ch
		}
		return ch
	}
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c := NewClient(timeout)
			for j := range idx {
				// Disabled entries are the user's own choice, so "off" is exact.
				// An empty address stays a probe verdict (bad_url) instead of
				// pretending the source was switched off.
				if !sources[j].Enabled {
					results[j] = Result{State: "off"}
					continue
				}
				if !deadline.IsZero() && time.Now().After(deadline) {
					results[j] = Result{State: "limited", Reason: ReasonBudget}
					continue
				}
				slot := slotFor(sources[j].API)
				slot <- struct{}{}
				if !deadline.IsZero() && time.Now().After(deadline) {
					<-slot
					results[j] = Result{State: "limited", Reason: ReasonBudget}
					continue
				}
				var r Result
				if quick && prevOK[sources[j].ID] {
					r = verifyLimit(c, sources[j].API, deadline, 3)
					if r.State != "ok" && (deadline.IsZero() || time.Now().Before(deadline)) {
						r = Verify(c, sources[j].API, deadline)
					}
				} else {
					r = Verify(c, sources[j].API, deadline)
				}
				<-slot
				if r.State != "ok" && !deadline.IsZero() && time.Now().After(deadline) {
					// cut short by the budget: never report a partial probe as dead
					r.State = "limited"
					if r.Reason == "" || r.Reason == ReasonNotFound || r.Reason == ReasonServer {
						r.Reason = ReasonBudget
					}
				}
				results[j] = r
			}
		}()
	}
	for i := range sources {
		idx <- i
	}
	close(idx)
	wg.Wait()
	return results
}
