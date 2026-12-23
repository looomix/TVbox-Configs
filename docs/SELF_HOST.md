# Self-hosting & CLI

## Requirements

- Go 1.23+ (no third-party dependencies, no `go.sum` needed)
- Or Docker
- Network access to upstream feeds, probe targets and `https://live.hacks.tools/`

## Local run

```bash
go build -o bin/tvboxgen ./cmd/tvboxgen
./bin/tvboxgen -force                # full: fetch, probe, verify live, generate api/
./bin/tvboxgen                       # default 360h interval; full check when due or first run
./bin/tvboxgen -feed-only            # fetch upstream feeds and update sources/sources.json only
```

When run in a fork it reads `GITHUB_REPOSITORY` / `GITHUB_REF_NAME` automatically to generate your own subscription links; for local runs you can pass `-owner`, `-repo`, `-branch` manually.

## Common flags

| Flag | Default | Description |
| :-- | :-- | :-- |
| `-sources` | `sources/sources.json` | Main source library |
| `-feeds` | `sources/feeds.json` | Upstream feeds |
| `-groups` | `sources/groups.json` | Classification rules and dictionary |
| `-overrides` | `sources/overrides.json` | Add / block / patch entries |
| `-live` | `sources/live.json` | Live playlist list |
| `-out` | `api` | Output directory |
| `-interval` | `360h` | Skip if the last update is newer than this (`-force` ignores it) |
| `-deep-interval` | `360h` | Maximum interval between two full deep checks |
| `-timeout` / `-workers` / `-budget` | `8s` / `24` / `240s` | Per-request timeout, concurrency, total budget (0 = unlimited) |
| `-history` | `30` | Check history points kept per source for success rate / score |
| `-blacklist-after` | `3` | Consecutive failures before auto-blacklisting (0 = off) |
| `-probe-mirrors` | `true` | Test mirror routes and reorder them |
| `-feed-only` | `false` | Merge upstream feeds only |
| `-probe <url>` / `-probe-out` | — | Probe one source, optionally write JSON output |
| `-report` / `-why <name or API>` | — | Show `status.json` summary / one source's details |
| `-import <file>` | — | Import a local TXT/JSON list into `sources.json` |
| `-version` | — | Print version |

## Docker

```bash
docker build -t tvboxgen .
docker run --rm -v "$PWD:/workspace" -w /workspace tvboxgen -feed-only
docker run --rm -v "$PWD:/workspace" -w /workspace tvboxgen -force -workers=16 -budget=240s
```

## GitHub Actions

Included workflows:

- `.github/workflows/update.yml`: full update around the 1st/16th/31st of each month (about every 15 days) instead of daily checks; commits `api/` and `sources/`, and uploads a 14-day API snapshot.
- `.github/workflows/ci.yml`: runs gofmt, vet, `go test -race`, build and JSON validation on PR/push.
- `.github/workflows/release.yml`: pushing a `v*` tag builds Linux/macOS/Windows binaries and publishes a Release with `SHA256SUMS.txt`.

Optional secret: `TVBOX_WEBHOOK_URL`. When the number of working sources drops by more than 20% compared with the previous run, a JSON payload is POSTed to this URL (with `msg_type/content/text` fields, compatible with Feishu and generic bots).

## Fork tips

1. After forking, enable Actions and require `CI / test` to pass in the default branch protection rule.
2. Maintain your own sources by editing only `sources/`; do not enable GitHub Pages, since this project does not generate a static site.
3. For a custom domain/proxy, see the template under `deploy/cloudflare-worker/`.