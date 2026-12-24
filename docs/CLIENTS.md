# 客户端兼容性

| 客户端 | 配置文件 | 说明 |
| :-- | :-- | :-- |
| TVBox / YSC | `api/tvbox.json` | Type 1 CMS 站点；`lives` 数组（TXT type 0，M3U type 1） |
| TVBox / YSC 精简版 | `api/lite/tvbox.json` | 可搜索且滚动成功率 ≥ 80% 的源 |
| TVBox / YSC 多仓 | `api/tvbox.txt` | `线路名,配置地址`；包含全部镜像线路 |
| MoonTV / LunaTV / KatelyaTV / DecoTV / MoonTVPlus | `api/moontv.json` | `api_site` 映射 + `lives` 映射；Base58 文本订阅位于 `api/base58/moontv.txt` |
| LibreTV / EchoTV / LibreSpark 分支 | `api/libretv.json` | 带 `isAdult` 的 `sources[]`；`liveSources[]` |
| OuonnkiTV / KVideo | `api/list.json` | 通用 JSON 数组；纯数组格式不含直播字段 |
| 脚本 / 看板 | `api/healthy.json`、`api/manifest.json` | 健康列表与校验清单 |

## 受限分桶

- 18+：`api/18plus/tvbox.json`、`api/18plus/moontv.json`、`api/18plus/libretv.json`、`api/18plus/list.json`
- 成人：`api/adult/tvbox.json`、`api/adult/moontv.json`、`api/adult/libretv.json`、`api/adult/list.json`
- 每个分桶还包含 `lite/` 变体以及年龄门槛说明 `README.md`。
- README 有意不列出受限分桶的链接。

## TVBox / YSC 配置方法

1. 打开 **设置 → 配置地址**（YSC 为 **仓库管理**）。
2. 粘贴 README 中的 Raw / gh-proxy / jsDelivr / ghfast 链接。
3. 选择导入的配置；直播源会自动出现在电视直播栏目下。

## 兼容性契约

自动化测试（`cmd/tvboxgen/artifacts_test.go`）会校验每一种发布格式：必需字段、`isAdult`、内嵌直播地址、Base58 往返编码、18+/成人/综合分桶隔离、站点 key 无重复、manifest 校验和以及与 schema 兼容的 JSON 结构。