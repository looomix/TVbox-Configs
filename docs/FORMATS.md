# 输出格式

所有文件均由 `tvboxgen` 基于同一次探测结果生成到 `api/` 下，并按分桶隔离目录：

- `api/` — 综合完整配置；`api/lite/` — 综合精简配置（仅包含 `searchable=true` 且滚动成功率 ≥ 80% 的源）。
- `api/18plus/` 与 `api/18plus/lite/` — 18+ 分桶（`group=18+`，例如 “TVBox 18+ API” Feed）。
- `api/adult/` 与 `api/adult/lite/` — 成人分桶（`group=成人`、🔞 或 `isAdult=true`）。
- 18+ 与成人分桶永远不会互相混合，也不会进入综合配置或 `api/categories/`。**每个生成的配置都会内嵌 `sources/live.json` 中已启用的直播源。**
- 每个受限目录还包含年龄门槛说明 `README.md`。

## 文件列表

| 文件 | 说明 |
| :-- | :-- |
| `tvbox.json` | TVBox / YSC 单仓配置：`sites` type=1，`lives` 数组（TXT type=0，M3U type=1） |
| `tvbox.txt` | TVBox 多仓入口：`线路名,配置地址`，包含全部镜像线路 |
| `moontv.json` | MoonTV / LunaTV 配置：`api_site` 对象 + `lives` 对象（name/url/ua/epg） |
| `libretv.json` | LibreTV-SourceList：`{name, sources:[{name,url,detail,isAdult}], liveSources:[{name,url}]}` |
| `list.json` | 通用 JSON 数组：`{id,name,url,baseUrl,detailUrl,timeout,group,enabled,isEnabled}` |
| `sources.txt` | `名称\|API\|json\|verified`；直播源以 `#` 注释形式列在文件顶部 |
| `base58/moontv.txt` | `moontv.json` 原始字节的 Base58（比特币字母表）编码，用作文本订阅 |
| `healthy.json` | 已验证源健康列表（score / priority / success_rate / tags / score_breakdown），供脚本与看板使用 |
| `mirror.json` | 每个文件的全部镜像线路（gh-proxy、jsDelivr、Raw、ghproxy、ghfast）以及外部直播源 |
| `index.json` | 根订阅索引：按最近一次测速排序的 `tvbox.json` 镜像列表 |
| `manifest.json` | 单一机器可读入口：生成器版本、数量统计、分桶、带 SHA-256 校验和的文件列表 |
| `categories/index.json` + `<slug>.json` | 非受限分类的 TVBox 配置与索引；slug 见下表 |

### 分类 slug

| 分组 | Slug | 分组 | Slug |
| :-- | :-- | :-- | :-- |
| 综合 | `general` | 影视 | `video` |
| 动漫 | `anime` | 综艺 | `variety` |
| 短剧 | `short` | 少儿 | `kids` |
| 体育 | `sports` | 资讯 | `news` |
| 纪录片 | `documentary` | 4K | `4k` |
| 其他 | `other` | | |

分类同时包含主分组和从探测响应推导出的内容标签（`4K`、`anime`、`documentary` 等），因此 `综合` 分组中的源也可以出现在 `4k.json` 中。

### 直播源

`sources/live.json` 中已启用的条目会写入 TVBox 的 `lives` 数组、MoonTV 的 `lives` 对象、LibreTV/EchoTV 的 `liveSources`、`sources.txt` 注释、`mirror.json` 的 `live` 分组以及分类配置。默认直播源为 `https://live.hacks.tools/tv/iptv4.txt`。`base58/moontv.txt` 内嵌相同的 `lives` 映射。纯数组格式（`list.json`）不支持直播字段，因此不包含该项。

### 状态、历史与统计

- `status.json` — 精简公开报告：`mode`（full/quick）、`region`、`regions`、`deep_checked_at`、`next_deep_at`、`feeds[]`（状态、failed_runs、quarantined）、`live[]`、`mirror_routes[]` 以及逐源状态。逐源字段：`success_rate`（最近 30 次检查）、可解释的 `score` 与 `score_breakdown`（uptime 55 / latency 15 / search 10 / catalogue 10 / playback 10）、`priority`、`tags`、`playable`、`play_checked`、`play_url`、`region`、`duplicate_of`、`streak`、`whitelisted`、`pinned`、`blacklisted`、`first_seen`、`last_ok_at`、`aliases`。
- `history.json` — 从 `status.json` 拆出的逐源滚动检查历史，用于保持公开报告精简。`limited` 观察为中性记录，不会延长连续失败计数。
- `changes.json` — 对比上次发布的 added / recovered / dropped / removed 源名称。
- `feed.xml` — 用于更新通知的 Atom 订阅。
- `stats.json` — 每次运行一个快照（最多 90 条），记录源数量、平均延迟、Feed/直播可用性以及综合/18+/成人站点数。
- 自动拉黑的源会从所有订阅配置中排除，但仍保留在 `status.json` 中，验证恢复后会自动回归。只有连续 `down` 检查才计入 `-blacklist-after`；短暂的 `limited` 结果（超时、DNS、反爬）不会导致拉黑。

机器可读的 JSON Schema 位于 `schemas/`，CI 中通过 `scripts/validate_schemas.py` 校验（覆盖 tvbox、moontv、libretv、clientlist、healthy、manifest、status、history）。