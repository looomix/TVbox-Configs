# 自建与命令行

## 环境要求

- Go 1.23+（无第三方依赖，无需 `go.sum`）
- 或 Docker
- 可访问上游 Feed、探测目标与 `https://live.hacks.tools/` 的网络

## 本地运行

```bash
go build -o bin/tvboxgen ./cmd/tvboxgen
./bin/tvboxgen -force                # 全量：抓取、探测、验证直播、生成 api/
./bin/tvboxgen                       # 默认 360h 间隔；到期或首次运行时执行全量检查
./bin/tvboxgen -feed-only            # 仅抓取上游 Feed 并更新 sources/sources.json
```

在 Fork 仓库中运行时会自动读取 `GITHUB_REPOSITORY` / `GITHUB_REF_NAME`，生成属于你的订阅链接；本地运行时可手动传入 `-owner`、`-repo`、`-branch`。

## 常用参数

| 参数 | 默认值 | 说明 |
| :-- | :-- | :-- |
| `-sources` | `sources/sources.json` | 主源库 |
| `-feeds` | `sources/feeds.json` | 上游 Feed |
| `-groups` | `sources/groups.json` | 分类规则与词典 |
| `-overrides` | `sources/overrides.json` | 新增 / 屏蔽 / 修补条目 |
| `-live` | `sources/live.json` | 直播源列表 |
| `-out` | `api` | 输出目录 |
| `-interval` | `360h` | 若上次更新距今不足该时长则跳过（`-force` 忽略） |
| `-deep-interval` | `360h` | 两次全量深度检查的最大间隔 |
| `-timeout` / `-workers` / `-budget` | `8s` / `24` / `240s` | 单请求超时、并发数、总预算（0 表示不限制） |
| `-history` | `30` | 每个源保留的检查历史点数，用于成功率与评分 |
| `-blacklist-after` | `3` | 连续失败多少次后自动拉黑（0 表示关闭） |
| `-probe-mirrors` | `true` | 测试镜像线路并重新排序 |
| `-feed-only` | `false` | 仅合并上游 Feed |
| `-probe <url>` / `-probe-out` | — | 探测单个源，可选输出 JSON |
| `-report` / `-why <名称或API>` | — | 显示 `status.json` 摘要 / 单个源详情 |
| `-import <file>` | — | 将本地 TXT/JSON 列表导入 `sources.json` |
| `-version` | — | 打印版本 |

## Docker

```bash
docker build -t tvboxgen .
docker run --rm -v "$PWD:/workspace" -w /workspace tvboxgen -feed-only
docker run --rm -v "$PWD:/workspace" -w /workspace tvboxgen -force -workers=16 -budget=240s
```

## GitHub Actions

内置工作流：

- `.github/workflows/update.yml`：每月 1/16/31 日附近（约每 15 天）执行一次全量更新，而非每日检查；提交 `api/` 与 `sources/`，并上传 14 天有效期的 API 快照。
- `.github/workflows/ci.yml`：在 PR/推送时运行 gofmt、vet、`go test -race`、构建与 JSON 校验。
- `.github/workflows/release.yml`：推送 `v*` 标签时构建 Linux/macOS/Windows 二进制，并发布带 `SHA256SUMS.txt` 的 Release。

可选 Secret：`TVBOX_WEBHOOK_URL`。当可用源数量相比上次运行下降超过 20% 时，会向该地址 POST 一条 JSON 消息（包含 `msg_type/content/text` 字段，兼容飞书与通用机器人）。

## Fork 建议

1. Fork 后启用 Actions，并在默认分支保护规则中要求 `CI / test` 通过。
2. 只需编辑 `sources/` 即可维护自己的源；`web/` 中的健康看板是可选的——如需发布请启用 GitHub Pages（Source 选择 GitHub Actions），不需要则跳过 Pages。
3. 如需自定义域名/代理，可参考 `deploy/cloudflare-worker/` 中的模板。