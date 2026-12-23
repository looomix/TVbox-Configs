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

More routes are listed in [api/mirror.json](api/mirror.json). For TVBox / YSC: Settings → Config URL, then paste any link above; in YSC, enable the imported config under Repo Management.

### Documentation

- [Client compatibility](docs/CLIENTS.md) · [Operations guide](docs/OPERATIONS.md) · [Output formats](docs/FORMATS.md)
- [Architecture](docs/ARCHITECTURE.md) · [Self-hosting & CLI](docs/SELF_HOST.md) · [FAQ](docs/FAQ.md)
- [Source health dashboard](https://looomix.github.io/TVbox-Configs/) · [Machine-readable manifest](api/manifest.json) · [Atom updates](api/feed.xml)

## Notes

- This is a config text generator. It does not store or proxy any audio/video content. See [Disclaimer](DISCLAIMER_EN.md), [Contributing](CONTRIBUTING.md), [Security](SECURITY.md), [Takedown](docs/TAKEDOWN.md).
- License: [MIT](LICENSE).