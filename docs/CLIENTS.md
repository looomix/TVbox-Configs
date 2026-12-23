# Client Compatibility

| Client | File | Notes |
| :-- | :-- | :-- |
| TVBox / YSC | `api/tvbox.json` | Type 1 CMS sites; `lives` array (TXT type 0, M3U type 1) |
| TVBox / YSC lite | `api/lite/tvbox.json` | Searchable sources with rolling success rate ≥ 80% |
| TVBox / YSC multi-repo | `api/tvbox.txt` | `route name,config URL`; all mirror routes |
| MoonTV / LunaTV / KatelyaTV / DecoTV / MoonTVPlus | `api/moontv.json` | `api_site` map + `lives` map; Base58 text subscription at `api/base58/moontv.txt` |
| LibreTV / EchoTV / LibreSpark forks | `api/libretv.json` | `sources[]` with `isAdult`; `liveSources[]` |
| OuonnkiTV / KVideo | `api/list.json` | Shared JSON array; pure-array format has no live field |
| Scripts / dashboards | `api/healthy.json`, `api/manifest.json` | Health list and checksum manifest |

## Restricted buckets

- 18+: `api/18plus/tvbox.json`, `api/18plus/moontv.json`, `api/18plus/libretv.json`, `api/18plus/list.json`
- Adult: `api/adult/tvbox.json`, `api/adult/moontv.json`, `api/adult/libretv.json`, `api/adult/list.json`
- Each bucket also has `lite/` variants and an age-gate `README.md`.
- README intentionally does not list restricted links.

## Setting up TVBox / YSC

1. Open **Settings → Config URL** (YSC: **Repo Management**).
2. Paste a Raw / gh-proxy / jsDelivr / ghfast link from the README.
3. Select the imported config; live playlists appear under the Live TV section automatically.

## Compatibility contract

Automated tests (`cmd/tvboxgen/artifacts_test.go`) verify every published format: required
fields, `isAdult`, embedded live URLs, Base58 round-trip, separation of 18+/adult/general
buckets, duplicate-free site keys, manifest checksums and schema-compatible JSON shapes.