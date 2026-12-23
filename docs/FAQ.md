# FAQ

## Which subscription link should I use?

- TVBox / YSC: `api/tvbox.json`; for more stability use `api/lite/tvbox.json`.
- Multi-repo / TXT-only clients: `api/tvbox.txt`.
- MoonTV / LunaTV: `api/moontv.json`; text subscription: `api/base58/moontv.txt`.
- LibreTV / EchoTV: `api/libretv.json`.
- OuonnkiTV / KVideo: `api/list.json`.

Every config embeds the live playlist `https://live.hacks.tools/tv/iptv4.txt`; it appears under
the Live TV / TV section of your client. The health dashboard is published from the `web/`
directory by GitHub Pages.

## Why are there fewer sources than upstream?

Only sources whose probe returns a real catalogue with playable links (`state=ok`) are
published. HTML pages, empty lists, 403 responses, timeouts and plugin-only jars stay in
`status.json` as `unverified` or `down` and never reach a subscription. Use
`./bin/tvboxgen -why <name-or-api>` to inspect the decision, including score breakdown, tags
and playback verification.

## Why did a source work today and disappear tomorrow?

Three consecutive `down` checks (`-blacklist-after=3`) trigger automatic blacklisting and remove
the source from subscriptions; it returns automatically once probes succeed again. Transient
`limited` results (timeout, DNS, anti-bot) do not count towards that streak. Manual controls live
in `sources/overrides.json`:

```json
{
  "version": 1,
  "blocked": ["example.com/api.php/provide/vod"],
  "whitelisted": ["https://stable.example.com/api.php/provide/vod"],
  "pinned": ["https://fast.example.com/api.php/provide/vod"],
  "sources": [],
  "patch": [
    { "api": "https://example.com/api.php/provide/vod", "name": "New name", "group": "动漫", "enabled": true }
  ]
}
```

- `blocked` — never publish this endpoint.
- `whitelisted` — never auto-blacklist, even if the latency threshold is missed.
- `pinned` — always rank first in priority ordering.
- `sources` — add an endpoint directly.
- `patch` — rename, re-group, disable, whitelist or pin an existing endpoint.

## Where do 18+ and adult buckets live?

They are separate directories and never appear in general or category configs:

- `api/18plus/` and `api/18plus/lite/` — feeds explicitly pinned with `group: "18+"` (for example the "TVBox 18+ API" upstream).
- `api/adult/` and `api/adult/lite/` — sources matching adult keyword rules, carrying 🔞 or `isAdult=true`.

When one endpoint appears in multiple upstreams, priority is `18+` > `adult` > general, so a
dedicated restricted source never leaks into the general list. Both buckets use the same probe
and scoring rules; README does not list their links, construct them from `api/18plus/tvbox.json`
or `api/adult/tvbox.json`.

## `raw.githubusercontent.com` is blocked

Prefix the link with `https://gh-proxy.com/` or use
`https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/<file>`. `api/mirror.json` lists all
routes for every file and `api/index.json` is sorted by measured speed. For forks, replace
`looomix/TVbox-Configs` with your own `owner/repo`.

## How do I add a source, change a category or add a live playlist?

Edit `sources/overrides.json`, `sources/groups.json` or `sources/live.json` and open a PR.
Actions detects that these files are newer than `api/status.json` and runs a fresh generation.
Field details are in [Contributing](../CONTRIBUTING.md).

## Does the project publish a GitHub Pages site?

Yes. The read-only health dashboard in `web/` is deployed by `.github/workflows/pages.yml`
together with `api/`. Subscription links still use raw/gh-proxy/jsDelivr; the Pages site is for
status visualisation only.

## Disclaimer

This project only aggregates and probes public API text. It does not store, proxy or transcode
any audio/video content. Read [Disclaimer](../DISCLAIMER_EN.md) before use.