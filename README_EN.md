# TVbox-Configs

Aggregates public video endpoints, verifies each one against a real CMS response, deduplicates and classifies them, then publishes subscriptions that TVBox, YSC and MoonTV clients can import directly. GitHub Actions regenerates every Monday 00:00 (UTC+8); edits can be published immediately from the admin page.

[中文](README.md) · [Admin page](https://looomix.github.io/TVbox-Configs/) · [Live status](api/status.json)

## Quick start

TVBox / YSC: Settings → Config URL, paste:

```
https://ghproxy.net/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json
```

If it fails, switch routes in order: `gh-proxy.org` → `ghfast.top` → Raw direct → GitHub Pages. The admin page lists and copies every route.

In YSC, enable the repository under "Repository Management" after import; delete the old config and clear the cache before changing the URL.

## Subscription files

| File | Clients | How to use |
| :-- | :-- | :-- |
| `api/tvbox.json` | TVBox / YSC | Single-repo config URL |
| `api/tvbox.txt` | Multi-repo TVBox / YSC | Multi-repo TXT index |
| `api/moontv.json` | MoonTV / LunaTV / KatelyaTV / DecoTV / MoonTVPlus | Paste JSON |
| `api/list.json` | OuonnkiTV / KVideo / LibreTV | JSON array of sources |
| `api/sources.txt` | Clients accepting `name\|API` | Plain text list |
| `api/healthy.json` | Scripts / dashboards | Verified sources only, with latency, group and searchable flag |

`status.json`, `mirror.json` and `index.json` are internal data — do not use them as a client config. `probe.json` is produced on demand by the cloud check behind the page's "Test" button.

## Maintenance

- Only endpoints that verify (a real vod list with playable links) reach the subscription.
- The admin page can add, bulk import, test, edit, enable/disable and delete; edits are written to `sources/sources.json` and published on "Regenerate now" or the weekly run. Read-only without a token.
- Deletions are recorded in `removed`, so feeds never re-add them; `sources/feeds.json` is a one-shot queue that clears after a successful fetch.

## Deploy

1. Fork the repo and enable the workflows under Actions.
2. Settings → Pages: `Deploy from a branch`, branch `main`, folder `/ (root)`.
3. Make the repo Public and enter a fine-grained token with `Contents` and `Actions` read/write for this repo in the admin page.

Subscription URLs follow your own account and repository automatically.

## Disclaimer

This project only generates config text. It does not store, cache, proxy or distribute any audio or video content. Endpoints are entered by the user or come from third-party lists the user configures; the project does not own them and makes no warranty on their content, copyright status, legality or availability. Use at your own risk and comply with local law.
