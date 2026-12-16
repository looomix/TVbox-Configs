# TVbox-Configs

[![CI](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml)
[![Update](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

Aggregates public video source lists, deduplicates them, probes every endpoint and publishes multi-client configs. GitHub Actions runs a daily quick check and a full deep check every 15 days, regenerating `api/`.

## Subscription links

| Client / Purpose | URL |
| :-- | :-- |
| TVBox / YSC | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json |
| TVBox / YSC lite | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json |
| TVBox / YSC multi-repo | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt |
| MoonTV / LunaTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json |
| LibreTV / EchoTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json |
| OuonnkiTV / KVideo | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json |
| Plain text list | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt |
| Live TV (embedded in every config) | https://live.hacks.tools/tv/iptv4.txt |

If `raw.githubusercontent.com` is unreachable, prefix the URL with `https://gh-proxy.com/` or use `https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json`. All routes are listed in [api/mirror.json](api/mirror.json).

## Notes

- Only endpoints that pass verification (a real vod list with playable links) are published; every generated config embeds the live playlist above.
- Sources marked "成人" or 🔞 are generated separately under `api/adult/` (plus `lite/`); their links are intentionally omitted here.
- Source settings live in [sources/](sources/): `feeds.json`, `overrides.json`, `groups.json`, `live.json`.
- This is a config text generator. It does not store or proxy any audio/video content. See [Disclaimer](DISCLAIMER_EN.md), [Contributing](CONTRIBUTING.md), [Self-hosting & CLI](docs/SELF_HOST.md).
- License: [MIT](LICENSE).