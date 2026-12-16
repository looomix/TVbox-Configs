# 自托管与 CLI

## 环境要求

- Go 1.23+（无第三方依赖，无需 `go.sum`）
- 或 Docker
- 可访问上游清单、探活目标与 `https://live.hacks.tools/` 的网络

## 本地运行

```bash
go build -o bin/tvboxgen ./cmd/tvboxgen
./bin/tvboxgen -force                # 全量：抓取、探活、校验直播、生成 api/
./bin/tvboxgen                       # 按 -interval / -deep-interval 自动决定 quick/full
./bin/tvboxgen -feed-only            # 只抓取上游并更新 sources/sources.json
```

在 fork 中运行会自动读取 `GITHUB_REPOSITORY` / `GITHUB_REF_NAME` 生成属于你的订阅链接；本地运行也可手动传入 `-owner`、`-repo`、`-branch`。

## 常用参数

| 参数 | 默认值 | 说明 |
| :-- | :-- | :-- |
| `-sources` | `sources/sources.json` | 主源库 |
| `-feeds` | `sources/feeds.json` | 上游清单 |
| `-groups` | `sources/groups.json` | 分类规则与词表 |
| `-overrides` | `sources/overrides.json` | 增删/屏蔽/补丁 |
| `-live` | `sources/live.json` | 直播源列表 |
| `-out` | `api` | 输出目录 |
| `-interval` | `24h` | 距上次更新不足该间隔则跳过（`-force` 忽略） |
| `-deep-interval` | `360h` | 两次全量深检的最大间隔 |
| `-timeout` / `-workers` / `-budget` | `8s` / `24` / `240s` | 单请求超时、并发、总预算（0 不限制） |
| `-history` | `30` | 每源保留的检查历史点数，用于成功率/评分 |
| `-blacklist-after` | `3` | 连续失败多少次自动黑名单（0 关闭） |
| `-probe-mirrors` | `true` | 实测镜像线路并重排 |
| `-feed-only` | `false` | 只合并上游 |
| `-probe <url>` / `-probe-out` | — | 单源探活并可选输出 JSON |
| `-report` / `-why <名称或API>` | — | 查看 `status.json` 摘要 / 单源详情 |
| `-import <file>` | — | 将本地 TXT/JSON 列表导入 `sources.json` |
| `-version` | — | 输出版本号 |

## Docker

```bash
docker build -t tvboxgen .
docker run --rm -v "$PWD:/workspace" -w /workspace tvboxgen -feed-only
docker run --rm -v "$PWD:/workspace" -w /workspace tvboxgen -force -workers=16 -budget=240s
```

## GitHub Actions

仓库自带：

- `.github/workflows/update.yml`：每日 00:00（北京时间）轻量巡检，满 15 天自动全量深检；提交 `api/` 与 `sources/`，并上传 14 天 API 快照。
- `.github/workflows/ci.yml`：PR/push 时执行 gofmt、vet、`go test -race`、build、JSON 校验。
- `.github/workflows/release.yml`：推送 `v*` 标签时构建 Linux/macOS/Windows 二进制并发布 Release 与 `SHA256SUMS.txt`。

可选 Secret：`TVBOX_WEBHOOK_URL`。当可用源数量相比上次下降超过 20% 时，会向该地址 POST JSON（包含 `msg_type/content/text` 字段，兼容飞书/通用机器人）。

## Fork 建议

1. Fork 后启用 Actions，并将默认分支保护设置为要求 `CI / test` 通过。
2. 想维护自己的源清单时，只改 `sources/` 下配置即可；不要开启 GitHub Pages，本项目不生成静态站点。
3. 如需自定义域名/代理，可参考 `deploy/cloudflare-worker/` 模板。