# 架构说明

```
sources/{feeds,overrides,groups,live,sources}.json
        │
        ▼
  internal/feed      抓取 + 多结构解析 + Base64 解码 + 分类/清洗
        │
        ▼
  internal/gen       NormalizeAPI 去重（保留别名）+ 配置渲染（TVBox/MoonTV/LibreTV/ClientList/Base58）
        │
        ▼
  internal/probe     并发探测（快速/全量、按域名限速、别名故障转移、
                     播放抽样、目录指纹、内容标签）
        │
        ▼
  internal/mirror    探测镜像线路并按延迟重排（gh-proxy/jsDelivr/Raw/ghproxy/ghfast）
        │
        ▼
  cmd/tvboxgen       流程编排、评分、status/history/manifest、统计、Atom 订阅、
                     Webhook、命令行诊断、写出 api/** 与 sources.json
```

## 模块说明

- **`internal/safehttp`** — 所有外部请求的统一入口。DNS 解析完成后拒绝私网、回环、CGNAT、链路本地、组播和未指定地址；每次重定向都会重新校验；仅允许 http/https。单元测试需显式放开 `127.0.0.1`。
- **`internal/feed`** — `Fetch` 会把 GitHub blob 链接规范化为 raw 链接，并按 raw → gh-proxy → jsDelivr 回退，响应体上限 4 MiB；`Parse` 支持 JSON 数组、`api_site`/`apiSite`/`sites_map`、`sites`/`list`/`sources`/`data`/`api_sites`、`名称|API`、`名称,API` 以及 Base64 包装内容，容忍 `//` 注释与尾随逗号，识别 `isAdult`，并丢弃回环占位地址。分类规则来自 `sources/groups.json`，受限分组始终优先。
- **`internal/model.groups`** — `成人` / `18+` 分类与合并优先级的唯一实现（`18+` > `成人` > 综合）。Feed 级别的 `group` 会把该源的全部条目固定到受限分组。
- **`internal/gen`** — `NormalizeAPI` 通过域名加前三个有意义的路径段识别同一站点（忽略 `ac/wd/pg/from/at...`）；`Dedupe` 将备用地址保留在 `Aliases`；`SitesOf`/`R18SitesOf`/`AdultSitesOf`/`LiteSitesOf` 只发布已启用、`state=ok`、未拉黑且非重复克隆的源，并按健康分排序。
- **`internal/probe`** — 先用关键词搜索验证 `searchable`，再尝试列表/XML/JSON 等请求形态。单次 404/5xx 不会判定源失效；网络异常只会记为 `limited`。`-verify-playback` 会为每个健康源抽样一个媒体链接（HTTP 200/206，HLS 还要求 `#EXTM3U`）；404/410 会降级为 `limited/playback_dead`。目录指纹和内容标签均来自探测返回的样本。
- **`internal/mirror`** — 内置默认回退顺序，运行时由 `Probe` 测速重排，并写入 `status.json.mirror_routes`。

## 探测与评分

- `score = uptime(55) + latency(15) + search(10) + catalogue(10) + playback(10)`，上限 100，并在 `status.json` 与 `healthy.json` 中给出逐项 `score_breakdown`。
- `limited` 观察会以 `limited:true` 写入历史，但不会延长连续失败计数；只有连续的 `down` 检查才会触发自动拉黑。
- 直播源优先使用运行预算的专用份额（1/8）进行探测，避免被视频源探测挤占。
- `-region` 用于标记运行区域（默认 `global`，也可通过 `TVBOX_REGION` 设置）；每次运行都会把汇总写入 `status.json.regions`，便于多节点部署。
- 目录指纹相同的跨域名克隆源只保留最快节点，并标记 `duplicate_of`，不再重复发布。

## 发布流程

- GitHub Actions 约每 15 天运行一次（`0 16 */15 * *`），参数为 `-interval=360h -deep-interval=360h`。
- 当 `sources/` 下的配置新于 `api/status.json` 时，会强制重新生成。
- 生成产物：`status.json`（精简）与 `history.json`（滚动历史）、`manifest.json`（校验和）、`changes.json`（对比上次发布）、`feed.xml`（Atom）、`stats.json`、六个配置分桶以及分类配置。
- `-rebuild` 可离线从现有 status/history 重建全部产物而不探测；`-verify-artifacts` 校验 manifest 校验和与 JSON 有效性；`scripts/validate_schemas.py` 按 `schemas/` 校验所有 JSON 产物。

## 命令行模式

`tvboxgen` 支持 `-report`、`-why <name|api>`、`-probe <url>`、`-import <file>`、`-rebuild`、
`-feed-only`、`-doctor`、`-diff`、`-export <csv>`、`-prune-days <n>`、`-recheck-blacklisted`、
`-verify-artifacts` 与 `-version`。完整参数请运行 `tvboxgen -h` 查看。