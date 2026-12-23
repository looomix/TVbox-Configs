# Operations Guide

## Daily and manual commands

```bash
./bin/tvboxgen -report              # summary of api/status.json
./bin/tvboxgen -why <name|api>      # decision trace for one source, including a live probe
./bin/tvboxgen -doctor              # configuration, feeds, live and artifact checks
./bin/tvboxgen -diff                # added / recovered / dropped / removed since last publish
./bin/tvboxgen -export out.csv      # export source status as CSV
./bin/tvboxgen -recheck-blacklisted # re-probe blacklisted sources and auto-recover
./bin/tvboxgen -prune-days 90       # trim history checkpoints older than 90 days
./bin/tvboxgen -rebuild             # regenerate api/ offline from status + history
```

## Probing model

- States: `ok` (valid catalogue), `limited` (host answered but not usable / network noise),
  `down` (explicit 404/410 or repeated 5xx), `off` (disabled by user).
- Only consecutive `down` checks extend the failure streak. `limited` is stored with
  `limited:true` and interrupts a streak without counting as death.
- `-blacklist-after=3` removes a source from subscriptions after 3 consecutive `down`
  checks; it returns automatically after a successful probe. `whitelisted` and `pinned`
  sources in `sources/overrides.json` are never auto-blacklisted.
- Live playlists are checked before sources with 1/8 of the run budget, so live verification
  is never starved by slow sources.
- `-verify-playback` samples one media link per healthy source. A 404/410 or broken HLS
  manifest downgrades the source to `limited/playback_dead`; inconclusive network errors do
  not.
- `-region` (or `TVBOX_REGION`) records the vantage label in per-source `region` and in
  `status.json.regions`. Run the generator from another network with a distinct label to add
  that vantage's summary; see the workflow `region` input for manual runs.

## Score formula

`score = uptime(55) + latency(15) + search(10) + catalogue(10) + playback(10)` capped at 100.
The exact components for every source are in `status.json.sources[].score_breakdown` and
`healthy.json.sites[].score_breakdown`. Pinned sources rank before score ordering.

## Feed health

`status.json.feeds[]` records `status` (`ok`/`error`/`budget`/`quarantined`), `failed_runs`
and `quarantined`. After 3 consecutive failures a feed is skipped for 24 hours, then retried.
`last_ok_at` and `stale` show whether the last successful fetch is older than 7 days.

## Artifacts and validation

- `status.json` is compact; full check history lives in `history.json`.
- `manifest.json` lists every published file with size and SHA-256; `-verify-artifacts`
  checks them and cross-checks status counts.
- `changes.json` records source-level changes vs the previous publish; `feed.xml` is an Atom
  feed of updates; `stats.json` keeps 90 daily snapshots for the dashboard.
- CI runs `scripts/validate_schemas.py` against `schemas/*.schema.json`.

## Monitoring and alerts

- `TVBOX_WEBHOOK_URL` receives a JSON message when verified sources drop by more than 20%.
- `-doctor` exits non-zero when core artifacts, live playlists or feeds are unhealthy, so it
  can be wired into any scheduler.
- The static dashboard in `web/` is deployed to GitHub Pages with `api/` and reads
  `status.json`, `history`-derived stats, `manifest.json` and `changes.json`.