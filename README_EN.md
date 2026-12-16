# TVbox-Configs

Aggregates several public video source lists, deduplicates and probes every endpoint, and publishes only **working sources**. GitHub Actions regenerates the configs every 15 days.

## Subscription links

| Client | URL |
| :-- | :-- |
| TVBox / YSC | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json |
| TVBox / YSC multi-repo | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt |
| MoonTV / LunaTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json |
| OuonnkiTV / KVideo / LibreTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json |
| Plain text list | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt |

If `raw.githubusercontent.com` is unreachable, prefix the URL with `https://gh-proxy.com/` or `https://ghfast.top/`.

## Notes

- Only endpoints that pass verification (a real vod list with playable links) are published; sources marked "成人" or 🔞 are generated separately under `api/adult/` and their links are not listed here.
- Upstream lists live in `sources/feeds.json`; each run fetches, deduplicates, probes and regenerates everything under `api/`.
- This project is a config text generator. It does not store or proxy any audio/video content. Read the [Disclaimer](DISCLAIMER_EN.md) ([中文](DISCLAIMER.md)) before use.