# 架构说明

```
sources/{feeds,overrides,groups,live,sources}.json
        │
        ▼
  internal/feed      抓取 + 多 schema 解析 + Base64 解包 + 分类/净化
        │
        ▼
  internal/gen       NormalizeAPI 去重（保留别名）+ 配置渲染（TVBox/MoonTV/LibreTV/ClientList/Base58）
        │
        ▼
  internal/probe     并发探活（quick/full 双模式、按域名限流、别名失败切换）
        │
        ▼
  internal/mirror    镜像线路（gh-proxy/jsDelivr/raw/ghproxy/ghfast）实测排序
        │
        ▼
  cmd/tvboxgen       编排、健康评分、统计、Webhook、写入 api/** 与 sources.json
```

## 关键模块

- **`internal/safehttp`**：所有出站请求的统一入口。DNS 解析后拒绝私有/回环/CGNAT/链路本地/组播/未指定地址；重定向逐跳校验；仅允许 http/https。单元测试通过包级开关显式放行 `127.0.0.1`。
- **`internal/feed`**：`Fetch` 支持 GitHub blob→raw 归一化、raw→gh-proxy→jsDelivr 回退与 4 MiB 上限；`Parse` 支持 JSON 数组、`api_site`/`apiSite`/`sites_map`、`sites`/`list`/`sources`/`data`/`api_sites`、`名称|API`、`名称,API` 与 Base64 包装；规则表可由 `sources/groups.json` 覆盖，成人规则永远优先匹配。
- **`internal/gen`**：`NormalizeAPI` 以 host + 前 3 个有效路径段（跳过 `ac/wd/pg/from/at...` 参数）识别同一站点；`Dedupe` 将被合并的同站点替代 URL 保存在 `Aliases`；`SitesOf` 仅输出 enabled 且 state=ok 且未被黑名单的源，按健康分排序。
- **`internal/probe`**：先尝试关键词搜索形态确认 searchable，再尝试列表/XML/JSON 等形态；单次 404/5xx 不判死，网络错误统一 limited；`RunMode` 在每日 quick 模式下对上次 ok 的源最多试 3 个形态，失败自动回退完整验证。
- **`internal/mirror`**：静态默认顺序 + 运行时 `Probe` 测速重排，结果写入 `status.json` 的 `mirror_routes`。

## 运行节奏

- 每日 cron 唤起（`-interval=24h`），若 `status.json` 距上次全量检查未满 `-deep-interval`（默认 360h）则运行 quick 模式。
- 手动 `-force`、首次运行、或无 `deep_checked_at` 时执行 full 模式。
- 源配置（feeds/overrides/groups/live/sources）比 `api/status.json` 新时，工作流自动强制一次全量生成。