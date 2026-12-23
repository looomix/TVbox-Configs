# Output Formats

All files are generated under `api/` by `tvboxgen` from one shared probe result.
Directories are isolated by bucket:

- `api/` — general full config; `api/lite/` — general lite config (only `searchable=true` sources with rolling success rate ≥ 80%).
- `api/18plus/` and `api/18plus/lite/` — 18+ bucket (`group=18+`, e.g. the "TVBox 18+ API" feed).
- `api/adult/` and `api/adult/lite/` — adult bucket (`group=成人`, 🔞 or `isAdult=true`).
- 18+ and adult never mix with each other, general configs or `api/categories/`. **Every generated config embeds the enabled playlists from `sources/live.json`.**
- Each restricted directory also contains an age-gate `README.md`.

## Files

| File | Description |
| :-- | :-- |
| `tvbox.json` | TVBox / YSC single-repo config: `sites` type=1, `lives` array (TXT type=0, M3U type=1) |
| `tvbox.txt` | TVBox multi-repo entry: `route name,config URL`, all mirror routes included |
| `moontv.json` | MoonTV / LunaTV config: `api_site` object + `lives` object (name/url/ua/epg) |
| `libretv.json` | LibreTV-SourceList: `{name, sources:[{name,url,detail,isAdult}], liveSources:[{name,url}]}` |
| `list.json` | Generic JSON array: `{id,name,url,baseUrl,detailUrl,timeout,group,enabled,isEnabled}` |
| `sources.txt` | `name\|API\|json\|verified`; live playlists are listed as `#` comments at the top |
| `base58/moontv.txt` | Base58 (Bitcoin alphabet) encoding of the exact `moontv.json` bytes, used as a text subscription |
| `healthy.json` | Verified source health list (score / priority / success_rate / tags / score_breakdown) for scripts and dashboards |
| `mirror.json` | Every mirror route for each file (gh-proxy, jsDelivr, Raw, ghproxy, ghfast) plus external live playlists |
| `index.json` | Root subscription index: `tvbox.json` mirror list ordered by the latest measured speed |
| `manifest.json` | Single machine-readable entry point: generator version, counts, buckets, file list with SHA-256 checksums |
| `categories/index.json` + `<slug>.json` | Non-restricted category TVBox configs and index; see slugs below |

### Category slugs

| Group | Slug | Group | Slug |
| :-- | :-- | :-- | :-- |
| General | `general` | Movies & TV | `video` |
| Anime | `anime` | Variety | `variety` |
| Short Drama | `short` | Kids | `kids` |
| Sports | `sports` | News | `news` |
| Documentary | `documentary` | 4K | `4k` |
| Other | `other` | | |

Categories include both the primary group and content tags derived from probe responses
(`4K`, `anime`, `documentary`, etc.), so a source in `综合` can still appear in `4k.json`.

### Live playlists

Enabled entries in `sources/live.json` are written to the TVBox `lives` array, the MoonTV
`lives` object, LibreTV/EchoTV `liveSources`, the `sources.txt` comments, the `live` group of
`mirror.json` and category configs. The default playlist is
`https://live.hacks.tools/tv/iptv4.txt`. `base58/moontv.txt` embeds the same `lives` map.
Pure-array formats (`list.json`) do not support a live field and leave it out.

### Status, history and statistics

- `status.json` — compact public report: `mode` (full/quick), `region`, `regions`, `deep_checked_at`, `next_deep_at`, `feeds[]` (status, failed_runs, quarantined), `live[]`, `mirror_routes[]` and per-source status. Per-source fields: `success_rate` (last 30 checks), explainable `score` + `score_breakdown` (uptime 55 / latency 15 / search 10 / catalogue 10 / playback 10), `priority`, `tags`, `playable`, `play_checked`, `play_url`, `region`, `duplicate_of`, `streak`, `whitelisted`, `pinned`, `blacklisted`, `first_seen`, `last_ok_at`, `aliases`.
- `history.json` — rolling per-source check history split out of `status.json` to keep the public report compact. `limited` observations are neutral and never extend the failure streak.
- `changes.json` — added / recovered / dropped / removed source names compared with the previous publish.
- `feed.xml` — Atom feed for update notifications.
- `stats.json` — one snapshot per run (max 90), with source counts, average latency, feed/live availability and general/18+/adult site counts.
- Auto-blacklisted sources are excluded from every subscription config but stay in `status.json` and return automatically once they verify again. Only consecutive `down` checks count towards `-blacklist-after`; transient `limited` results (timeout, DNS, anti-bot) never blacklist a source.

Machine-readable JSON Schemas live in `schemas/` and are validated in CI by
`scripts/validate_schemas.py` (tvbox, moontv, libretv, clientlist, healthy, manifest,
status, history).