# 输出格式说明

所有文件均由 `tvboxgen` 在 `api/` 下生成，同一次运行共享同一份探活结果。目录按分组隔离：

- `api/`：普通完整版，`api/lite/`：普通精简版（仅保留 `searchable=true` 且滚动成功率 ≥ 80% 的源）。
- `api/18plus/` 与 `api/18plus/lite/`：18+ 分组（对应 `group=18+`，如清单中的「TVBox 18+ 接口」上游）。
- `api/adult/` 与 `api/adult/lite/`：成人分组（对应 `group=成人` / 🔞 / `isAdult=true`）。
- 18+ 与成人互不混入，也都不进入普通配置和 `api/categories/`。**所有目录生成的配置都包含 `sources/live.json` 中启用的直播源。**

## 文件清单

| 文件 | 说明 |
| :-- | :-- |
| `tvbox.json` | TVBox / 影视仓单仓配置，`sites` type=1，`lives` 数组（TXT 直播 type=0，M3U type=1） |
| `tvbox.txt` | TVBox 多仓入口，`线路名,单仓配置URL`，包含全部镜像线路 |
| `moontv.json` | MoonTV / LunaTV 配置：`api_site` 对象 + `lives` 对象（name/url/ua/epg） |
| `libretv.json` / `echotv.json` | LibreTV-SourceList：`{name, sources:[{name,url,detail,isAdult}], liveSources:[{name,url}]}` |
| `list.json` / `ouonnkitv.json` / `kvideo.json` | 通用 JSON 数组：`{id,name,url,baseUrl,detailUrl,timeout,group,enabled,isEnabled}` |
| `sources.txt` | `名称\|API\|json\|verified`；顶部以 `#` 注释附带直播源 |
| `base58/moontv.txt` | `moontv.json` 原文字节的 Base58（Bitcoin 字母表）编码，用作订阅文本 |
| `healthy.json` | 已验证源健康清单（含 score / priority / success_rate / whitelisted），供脚本或看板使用 |
| `mirror.json` | 每个文件的全部镜像线路（gh-proxy、jsDelivr、raw、ghproxy、ghfast）及外链直播源 |
| `index.json` | 根订阅入口：按当前最快线路排序的 `tvbox.json` 镜像列表 |
| `categories/index.json` + `<slug>.json` | 非成人分组分类 TVBox 配置索引与单组配置；slug 见下表 |

### 分类 slug

| 分组 | slug | 分组 | slug |
| :-- | :-- | :-- | :-- |
| 综合 | `general` | 影视 | `video` |
| 动漫 | `anime` | 综艺 | `variety` |
| 短剧 | `short` | 少儿 | `kids` |
| 体育 | `sports` | 资讯 | `news` |
| 纪录片 | `documentary` | 4K | `4k` |
| 其他 | `other` | | |

### 直播源

`sources/live.json` 中启用的直播源会写入：TVBox `lives` 数组、MoonTV `lives` 对象、LibreTV/EchoTV `liveSources`、`sources.txt` 注释、`mirror.json` 的 `live` 分组，以及分类配置。默认内置 `https://live.hacks.tools/tv/iptv4.txt`。`base58/moontv.txt` 编码的 MoonTV 配置同样内含 `lives`；纯数组格式（`list.json` 等）协议本身不支持直播字段，不写入以免破坏客户端解析。

机器可读 JSON Schema 见仓库 `schemas/` 目录（tvbox / moontv / libretv / clientlist）。

### 状态与统计

- `status.json`：`mode`（full/quick）、`deep_checked_at`、`next_deep_at`、`feeds[]`（含 `group` 标记）、`live[]`、`mirror_routes[]` 以及逐源状态。逐源新增：`success_rate`（最近 30 次）、`score`（成功率×100 − 延迟秒×2 + 可搜索 5）、`priority`（按分数排序）、`whitelisted`、`blacklisted`（连续失败 ≥3）、`first_seen`、`last_ok_at`、`aliases`。
- `stats.json`：每次运行快照（最多保留 90 次），包含源数量、均值延迟、上游/直播可用数与普通/18+/成人站点数（`general_sites`、`r18_sites`、`adult_sites`）。
- 自动黑名单的源会从所有订阅配置中剔除，但仍保留在 `status.json`，探活恢复（state=ok 且 streak 清零）后自动回归。