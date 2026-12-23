# Changelog

## v3.0.0 — 2026-12-23

- **Reliable probing** — source history now stores neutral `limited` observations; only consecutive `down` checks count towards auto-blacklisting, so timeout/DNS/anti-bot noise no longer removes healthy sources. Live playlists are probed first with a dedicated budget slice (1/8), fixing the `live_ok=0` starvation.
- **Playback, scoring and tags** — optional sampled media playback verification (`-verify-playback`) checks HTTP 200/206 and HLS `#EXTM3U`; explainable score breakdown (uptime 55 / latency 15 / search 10 / catalogue 10 / playback 10); content tags derived from probe responses; cross-host clone detection by catalogue fingerprint (`duplicate_of`).
- **Multi-region metadata** — `-region` labels each run and stores per-region summaries in `status.json.regions`; all per-source records carry `region`.
- **Cleaner API surface** — `status.json` is compact; rolling history moved to `history.json`; new `manifest.json` (bucket list + SHA-256 checksums), `changes.json` (diff vs previous publish), `feed.xml` (Atom) and per-bucket `README.md` age gates under `api/18plus/` and `api/adult/`.
- **Idempotent publishing** — all artifacts use write-if-changed; `-rebuild` re-syncs live metadata and recomputes scores without probing; `-verify-artifacts` checks manifest checksums and JSON validity; `scripts/validate_schemas.py` validates every published JSON against JSON Schema in CI.
- **Overrides and feeds** — `overrides.json` supports `whitelisted`, `pinned`, patch `whitelist`/`pin` and validates conflicts; feed health records `status`, `failed_runs` and quarantine after 3 failures (24h cooldown).
- **Operator CLI** — `-doctor`, `-diff`, `-export <csv>`, `-prune-days`, `-recheck-blacklisted`, `-verify-artifacts`, `-verify-playback`, `-region`.
- **Dashboard and community** — static health dashboard in `web/` deployed by GitHub Pages; English issue templates and triage automation; release workflow pinned to action SHAs; docs reorganised (CLIENTS, OPERATIONS, TAKEDOWN) and fully translated to English.
- **CI hardening** — actions pinned to commit SHAs, Go module cache enabled, `staticcheck`, `govulncheck`, race tests, artifact checksum and schema validation.

## v2.2.0 — 2026-12-23

- Added an independent `18+` bucket: `api/18plus/` and `api/18plus/lite/` with full configs, mirrors, health list and subscription index, kept separate from `api/adult/`, general configs and category configs.
- `sources/feeds.json` supports a feed-level `group` field (`18+` / `成人`) to pin an entire upstream to a restricted bucket; merge priority is 18+ > adult > general.
- Classification rules extended: `groups.json` gained 18+ rules and adult keywords; `isAdult` / `adult` flags parsed and NSFW / 🔞 handling fixed.
- Parser tolerance for `//`, `/* */` comments and trailing commas; loopback proxy placeholders (`127.0.0.1`) dropped; CMS type 1 sites inside `sites` / `sources` configs preserved.
- Upstream feeds expanded with 12 lists/configs (persistent), including clvr024 tvbox-pub, Bensonliu666 tvbox-config, dxzhang456 mylist, chhjb cms-monitor and restricted sources.
- Stats gained `r18_sites`; README, FORMATS, FAQ and ARCHITECTURE updated.

## v2.1.0 — 2026-12-16

- Update cadence restored to ~15 days (`0 16 */15 * *`) with a `-interval=360h` guard.
- Upstream list reduced to three core feeds (资源组, puppet680 cms-config, 25175 tvyuan) and regenerated from a clean merged store.
- README subscription table lists Raw, gh-proxy, jsDelivr and ghfast links directly.

## v2.0.0 — 2026-12-16

- Security: added `internal/safehttp` SSRF guard (private/loopback/CGNAT/link-local/metadata blocking, per-hop redirect validation, response size and hop limits) used by all source, live, mirror and webhook requests.
- Generation: added `api/lite/`, `api/adult/lite/`, LibreTV / EchoTV, OuonnkiTV / KVideo configs, `base58/moontv.txt`, `api/categories/`, `api/stats.json`, and `sources/live.json` embedded in every config.
- Health: 30-day rolling success rate, health score, priority ranking, whitelist/auto-blacklist, alias failover, feed status with raw → gh-proxy → jsDelivr fallback, mirror latency re-ordering.
- Configuration: `sources/overrides.json`, `sources/groups.json`, `sources/live.json`.
- CLI: `-report`, `-why`, `-import`, `-version`, `-deep-interval`, `-blacklist-after`, `-probe-mirrors`.
- Engineering: CI gates, multi-platform release binaries, Dockerfile, Makefile, Issue/PR templates, Dependabot, documentation set and Cloudflare Worker template.

## v1.x

- Initial private version: 6 upstreams, dedupe + probe, TVBox/MoonTV configs, 15-day Actions refresh, separate adult directory.