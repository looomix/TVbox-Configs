# Changelog

## v2.2.0 — 2026-12-23

- 新增独立 `18+` 分组：`api/18plus/` 与 `api/18plus/lite/` 全套配置、镜像、健康清单和订阅索引，与 `api/adult/` 成人分组互不混入，也不进入主配置与分类配置。
- `sources/feeds.json` 支持 feed 级 `group` 字段（`18+` / `成人`），可将整个上游固定到受限分组；合并优先级为 18+ > 成人 > 普通分类。
- 分类规则扩充：`groups.json` 新增 18+ 规则，成人规则补齐 porn/肉视频/黄果/成人短剧/【黄】等关键词；解析 `isAdult` / `adult` 标记，修正 `NSFW` 与 `🔞` 的受限归类。
- 解析增强：容忍 TVBox 配置中的 `//`、`/* */` 注释与尾随逗号；跳过 `127.0.0.1` 等本机代理占位；保留 `sites` / `sources` 等配置结构中的 CMS（type 1）站点。
- 上游扩充：新增 clvr024 tvbox-pub、Bensonliu666 tvbox-config、dxzhang456 mylist、chhjb cms-monitor、Xboy1101、PikaChuCH、WKC0001、clun 自用/张佬/PG/18+ 等 12 个清单与配置（全部为 persistent）。
- 统计新增 `r18_sites`，`status.json` 的 feeds 记录 `group`；README、FORMATS、FAQ、ARCHITECTURE 与中英文说明同步更新。

## v2.1.0 — 2026-12-16

- 更新频率改回约 15 天一次，取消每日巡检；工作流仅在每月 1/16/31 日附近触发并以 `-interval=360h` 兜底。
- 上游清单精简为 3 个：资源组、puppet680 cms-config、25175 tvyuan（清空旧合并源库后重新生成）。
- README 订阅表直接列出 Raw、gh-proxy、jsDelivr、ghfast 四类镜像链接。

## v2.0.0 — 2026-12-16

开源版四阶段优化落地：

- 安全：新增 `internal/safehttp` SSRF 防护（私有/回环/CGNAT/链路本地/元数据地址拦截、重定向逐跳校验、响应体与跳数限制），源/直播/镜像/Webhook 请求统一走安全客户端。
- 生成：新增 `api/lite/`、`api/adult/lite/` 精简分层；新增 LibreTV / EchoTV、OuonnkiTV、KVideo 配置；新增 `base58/moontv.txt` 订阅；新增 `api/categories/` 分类配置与索引；新增 `api/stats.json` 每日趋势；新增直播源 `sources/live.json`（默认 `live.hacks.tools/tv/iptv4.txt`）并注入所有配置。
- 健康：30 天滚动成功率、健康评分、优先级排序、白名单/自动黑名单（连续失败 3 次）、去重别名失败切换、Feed 状态记录与回退链路（raw → gh-proxy → jsDelivr）、每日轻量巡检 + 15 天全量深检、镜像实测排序与 jsDelivr 线路。
- 配置化：`sources/overrides.json`（增删/屏蔽/补丁）、`sources/groups.json`（分类规则与词表）、`sources/live.json`。
- CLI：新增 `-report`、`-why`、`-import`、`-version`、`-deep-interval`、`-blacklist-after`、`-probe-mirrors` 等。
- 工程化：CI 门禁、Release 多平台二进制、Dockerfile、Makefile、Issue/PR 模板、Dependabot、贡献/安全/行为准则、架构/格式/自托管/FAQ 文档、Cloudflare Worker 模板。
- 清理：删除 GitHub Pages 静态站点遗留逻辑与失效注释，修正 URL 校验、去重别名合并与冗余代码。

## v1.x

- 初始私有版本：6 个上游聚合、去重探活、TVBox/MoonTV 配置、15 天 Actions 更新、成人独立目录输出。