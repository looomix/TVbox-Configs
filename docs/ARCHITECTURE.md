# Architecture

```
sources/{feeds,overrides,groups,live,sources}.json
        │
        ▼
  internal/feed      fetch + multi-schema parsing + Base64 decoding + classification/cleaning
        │
        ▼
  internal/gen       NormalizeAPI dedupe (keeps aliases) + config rendering (TVBox/MoonTV/LibreTV/ClientList/Base58)
        │
        ▼
  internal/probe     concurrent probing (quick/full, per-host limits, alias failover,
                     playback sampling, fingerprints, content tags)
        │
        ▼
  internal/mirror    mirror route probing and latency re-ordering (gh-proxy/jsDelivr/Raw/ghproxy/ghfast)
        │
        ▼
  cmd/tvboxgen       orchestration, scoring, status/history/manifest, stats, Atom feed,
                     webhook, CLI diagnostics, writing api/** and sources.json
```

## Modules

- **`internal/safehttp`** — single entry point for every outbound request. After DNS resolution it rejects private, loopback, CGNAT, link-local, multicast and unspecified addresses; every redirect hop is re-validated; only http/https are allowed. Unit tests opt into `127.0.0.1` explicitly.
- **`internal/feed`** — `Fetch` normalises GitHub blob→raw and falls back to raw→gh-proxy→jsDelivr with a 4 MiB cap; `Parse` handles JSON arrays, `api_site`/`apiSite`/`sites_map`, `sites`/`list`/`sources`/`data`/`api_sites`, `name|API`, `name,API` and Base64 wrappers, tolerates `//` comments and trailing commas, reads `isAdult` and drops loopback placeholders. Rules come from `sources/groups.json`; restricted buckets always win.
- **`internal/model.groups`** — single place for `成人` / `18+` classification and merge priority (`18+` > `adult` > general). A feed-level `group` pins every parsed source to a restricted bucket.
- **`internal/gen`** — `NormalizeAPI` identifies one station by host plus the first three meaningful path segments (skipping `ac/wd/pg/from/at...`); `Dedupe` keeps alternate URLs in `Aliases`; `SitesOf`/`R18SitesOf`/`AdultSitesOf`/`LiteSitesOf` publish enabled, `state=ok`, non-blacklisted, non-duplicate sources sorted by health score.
- **`internal/probe`** — keyword-search shapes prove `searchable`, then list/XML/JSON shapes are tried. A single 404/5xx never marks a source dead; network failures stay `limited`. `-verify-playback` samples one media link per healthy source (HTTP 200/206 + `#EXTM3U` for HLS); a 404/410 downgrades to `limited/playback_dead`. Fingerprints and content tags are derived from the catalogue sample.
- **`internal/mirror`** — static fallback order plus runtime `Probe` re-ordering written to `status.json.mirror_routes`.

## Probing and scoring

- `score = uptime(55) + latency(15) + search(10) + catalogue(10) + playback(10)`, capped at 100, exposed with a per-component `score_breakdown` in `status.json` and `healthy.json`.
- `limited` observations are recorded in history with `limited:true` and never extend the failure streak; only consecutive `down` checks trigger auto-blacklisting.
- Live playlists are probed first with a dedicated slice of the run budget (1/8), so source probing can never starve live verification.
- `-region` labels a run (default `global`, or `TVBOX_REGION`); each run records its summary in `status.json.regions` for multi-vantage setups.
- Cross-host clones with identical catalogue fingerprints are collapsed to the fastest host and marked `duplicate_of` instead of being republished.

## Publishing pipeline

- GitHub Actions runs every ~15 days (`0 16 */15 * *`) with `-interval=360h -deep-interval=360h`.
- Source config changes newer than `api/status.json` force a fresh generation.
- Generated output: `status.json` (compact) + `history.json` (rolling checks), `manifest.json` (checksums), `changes.json` (diff vs previous publish), `feed.xml` (Atom), `stats.json`, six config buckets and category configs.
- `-rebuild` regenerates all artifacts offline from existing status/history without probing; `-verify-artifacts` checks manifest checksums and JSON validity; `scripts/validate_schemas.py` validates every JSON artifact against `schemas/`.

## CLI modes

`tvboxgen` supports `-report`, `-why <name|api>`, `-probe <url>`, `-import <file>`, `-rebuild`,
`-feed-only`, `-doctor`, `-diff`, `-export <csv>`, `-prune-days <n>`, `-recheck-blacklisted`,
`-verify-artifacts` and `-version`. Run `tvboxgen -h` for the complete flag list.