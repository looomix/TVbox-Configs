# TVbox-Configs

[![CI](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml)
[![Update](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Aggregates public video source lists and TVBox configs, deduplicates them, probes every endpoint and publishes multi-client configs. GitHub Actions refreshes `api/` about once every 15 days.

## Subscription links (with mirrors)

| Client / Purpose | Raw | gh-proxy | jsDelivr | ghfast |
| :-- | :-- | :-- | :-- | :-- |
| TVBox / YSC | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) |
| TVBox / YSC lite | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/lite/tvbox.json) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) |
| TVBox / YSC multi-repo | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.txt) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) |
| MoonTV / LunaTV | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/moontv.json) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) |
| LibreTV / EchoTV | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/libretv.json) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) |
| OuonnkiTV / KVideo | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/list.json) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) |
| Plain text list | [link](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) | [link](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) | [link](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/sources.txt) | [link](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) |
| Live TV (embedded in every config) | [link](https://live.hacks.tools/tv/iptv4.txt) | - | - | - |

More routes are listed in [api/mirror.json](api/mirror.json).

## Notes

- Upstreams include ziyuanzu, puppet680 cms-config, 25175 tvyuan and the TVBox configs/source lists in [sources/feeds.json](sources/feeds.json). Only CMS endpoints can be probed; pure Spider/JS, plugin-only and HTML landing-page configs are intentionally skipped.
- Only endpoints that pass verification (a real vod list with playable links) are published; every generated config embeds the live playlist above.
- Restricted sources are split into two non-overlapping buckets: sources marked "18+" go to `api/18plus/`, while sources marked "成人" or 🔞 go to `api/adult/` (each has a `lite/` variant). Neither enters the main or category configs, and their links are intentionally omitted here.
- A feed can pin its bucket with `"group": "18+"` or `"group": "成人"`; otherwise `sources/groups.json` keyword rules classify entries. When one endpoint appears in several feeds, 18+ wins over 成人, and either wins over general categories.
- Source settings live in [sources/](sources/): `feeds.json`, `overrides.json`, `groups.json`, `live.json`.
- This is a config text generator. It does not store or proxy any audio/video content. See [Disclaimer](DISCLAIMER_EN.md), [Contributing](CONTRIBUTING.md), [Self-hosting & CLI](docs/SELF_HOST.md).
- License: [MIT](LICENSE).