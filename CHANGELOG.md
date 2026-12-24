# 更新日志

## v3.0.1 — 2026-12-24

- **探测与评分修复** — `-prune-days` 清理历史后会自动刷新 manifest 校验和并重算评分；`-rebuild` 与 `-recheck-blacklisted` 会恢复镜像顺序，并补写完整字段（统计、变更、更新时间与区域统计）；新增 `mirror.OrderFromStatuses` 持久化镜像顺序。
- **Feed 抓取修复** — 修正 `refs/heads/<branch>` 链接生成的 jsDelivr 分支错误；多候选镜像与重试均受总超时预算约束。
- **解析健壮性** — `repairJSON` 跳过字符串字面量，不再误处理其中的尾随逗号；Base64 解码结果为空时回退解析原始文本。
- **看板与产物校验** — 健康看板从 manifest 的 `config_url` 动态解析仓库地址，不再硬编码；支持自定义 `-out` 目录的 manifest 路径与 `-doctor` 源路径；补充 manifest 计数校验、CSV 刷新错误检查、黑名单源不参与优先级排序，以及 schema 校验脚本的 manifest 覆盖检查。
- **冗余清理** — 移除未使用的函数、参数与前端变量，精简重复逻辑。
- **精简工作流** — 删除每月自动生成 Issue 的 `Monthly Source Report` 工作流与无实际依赖更新需求的 Dependabot 配置，仅保留 CI、配置更新、看板部署、发布与 Issue 分诊。
- **全面中文化** — README、docs 文档、Issue/PR 模板、自动化分诊回复、Web 看板、生成产物的年龄门槛说明与更新说明全部切换为中文；法律免责声明保持中英双语（`DISCLAIMER.md` / `DISCLAIMER_EN.md`）。

## v3.0.0 — 2026-12-23

- **可靠探测** — 源历史改为记录中性的 `limited` 观察结果；只有连续的 `down` 检查才会计入自动拉黑，避免超时、DNS、反爬等噪声误删健康源。直播源优先探测并占用独立预算份额（1/8），修复 `live_ok=0` 的饥饿问题。
- **播放验证、评分与标签** — 支持可选的抽样媒体播放验证（`-verify-playback`），检查 HTTP 200/206 与 HLS `#EXTM3U`；提供可解释的评分明细（可用性 55 / 延迟 15 / 搜索 10 / 目录 10 / 播放 10）；根据探测响应推导内容标签；通过目录指纹识别跨域名克隆源（`duplicate_of`）。
- **多区域元数据** — `-region` 为每次运行打上区域标签，并在 `status.json.regions` 中保存各区域汇总；逐源记录包含 `region`。
- **更精简的 API 输出** — `status.json` 保持精简，滚动历史移至 `history.json`；新增 `manifest.json`（分桶列表与 SHA-256 校验和）、`changes.json`（对比上次发布的变更）、`feed.xml`（Atom 订阅）以及 `api/18plus/`、`api/adult/` 下的年龄门槛 `README.md`。
- **幂等发布** — 所有产物均采用“有变化才写入”；`-rebuild` 无需探测即可同步直播元数据并重算评分；`-verify-artifacts` 校验 manifest 校验和与 JSON 有效性；`scripts/validate_schemas.py` 在 CI 中按 JSON Schema 校验全部已发布 JSON。
- **覆盖配置与 Feed** — `overrides.json` 支持 `whitelisted`、`pinned` 及 patch 级的 `whitelist`/`pin` 并校验冲突；Feed 健康状态记录 `status`、`failed_runs`，连续失败 3 次后进入 24 小时隔离。
- **运维命令行** — 新增 `-doctor`、`-diff`、`-export <csv>`、`-prune-days`、`-recheck-blacklisted`、`-verify-artifacts`、`-verify-playback`、`-region`。
- **看板与社区** — `web/` 中的静态健康看板通过 GitHub Pages 部署；提供中文 Issue 模板与自动分诊；发布工作流固定到 Action SHA；文档重新整理（CLIENTS、OPERATIONS、TAKEDOWN）。
- **CI 加固** — Actions 固定到 commit SHA，启用 Go 模块缓存，运行 `staticcheck`、`govulncheck`、race 测试、产物校验和与 schema 校验。

## v2.2.0 — 2026-12-23

- 新增独立的 `18+` 分桶：`api/18plus/` 与 `api/18plus/lite/`，包含完整配置、镜像、健康列表与订阅索引，并与 `api/adult/`、综合配置及分类配置严格隔离。
- `sources/feeds.json` 支持 Feed 级别的 `group` 字段（`18+` / `成人`），可将整个上游固定到受限分桶；合并优先级为 18+ > 成人 > 综合。
- 分类规则扩展：`groups.json` 增加 18+ 规则与成人关键词；解析 `isAdult` / `adult` 标记并修复 NSFW / 🔞 处理。
- 解析器兼容 `//`、`/* */` 注释与尾随逗号；丢弃回环代理占位地址（`127.0.0.1`）；保留 `sites` / `sources` 配置中的 CMS type 1 站点。
- 上游 Feed 扩充 12 个列表/配置（持久化），包括 clvr024 tvbox-pub、Bensonliu666 tvbox-config、dxzhang456 mylist、chhjb cms-monitor 及受限源。
- 统计新增 `r18_sites`；同步更新 README、FORMATS、FAQ 与 ARCHITECTURE。

## v2.1.0 — 2026-12-16

- 更新周期恢复为约 15 天（`0 16 */15 * *`），配合 `-interval=360h` 间隔保护。
- 上游列表精简为三个核心 Feed（资源组、puppet680 cms-config、25175 tvyuan），并从干净的合并库重新生成。
- README 订阅表直接列出 Raw、gh-proxy、jsDelivr 与 ghfast 链接。

## v2.0.0 — 2026-12-16

- 安全：新增 `internal/safehttp` SSRF 防护（拦截私网/回环/CGNAT/链路本地/元数据地址，逐跳校验重定向，限制响应大小与跳转次数），所有源、直播、镜像与 Webhook 请求均经由该模块。
- 生成：新增 `api/lite/`、`api/adult/lite/`、LibreTV / EchoTV、OuonnkiTV / KVideo 配置、`base58/moontv.txt`、`api/categories/`、`api/stats.json`，并在所有配置中内嵌 `sources/live.json`。
- 健康：30 天滚动成功率、健康评分、优先级排序、白名单/自动拉黑、别名故障转移、Feed 状态与 raw → gh-proxy → jsDelivr 回退、镜像延迟重排。
- 配置：`sources/overrides.json`、`sources/groups.json`、`sources/live.json`。
- 命令行：`-report`、`-why`、`-import`、`-version`、`-deep-interval`、`-blacklist-after`、`-probe-mirrors`。
- 工程：CI 门禁、多平台发布二进制、Dockerfile、Makefile、Issue/PR 模板、Dependabot、文档体系以及 Cloudflare Worker 模板。

## v1.x

- 初始私有版本：6 个上游、去重与探测、TVBox/MoonTV 配置、15 天 Actions 自动刷新、独立成人目录。