# TVbox-Configs

聚合公开视频接口，逐条按真实 CMS 响应探活、去重、分类，输出 TVBox / 影视仓 / MoonTV 等客户端可直接导入的订阅文件。GitHub Actions 每周一 00:00（北京时间）重新生成一次；源有改动可在管理页立即触发。

[English](README_EN.md) · [管理页](https://looomix.github.io/TVbox-Configs/) · [实时状态](api/status.json)

## 快速开始

TVBox / 影视仓：设置 → 配置地址，填入：

```
https://ghproxy.net/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json
```

打不开时按顺序换线路：`gh-proxy.org` → `ghfast.top` → Raw 直连 → GitHub Pages。管理页「订阅地址」可一键复制全部线路。

影视仓导入后在「仓库管理」启用；换地址前先删旧配置并清缓存。

## 订阅文件

| 文件 | 客户端 | 用法 |
| :-- | :-- | :-- |
| `api/tvbox.json` | TVBox / 影视仓 | 单仓配置地址 |
| `api/tvbox.txt` | 支持多仓的 TVBox / 影视仓 | 多仓 TXT 入口 |
| `api/moontv.json` | MoonTV / LunaTV / KatelyaTV / DecoTV / MoonTVPlus | 粘贴 JSON |
| `api/list.json` | OuonnkiTV / KVideo / LibreTV | 数组源清单 |
| `api/sources.txt` | 接受 `名称\|API` 的客户端 | 纯文本清单 |
| `api/healthy.json` | 脚本 / 看板 | 仅可用源，含延迟、分类、可搜标记 |

`status.json`、`mirror.json`、`index.json` 为内部数据，不要填进客户端；`probe.json` 由网页「测试」触发的云端检测按需生成。

## 维护

- 只有探测通过（返回真实片单且带可播链接）的源才会写进订阅。
- 管理页支持新增、批量导入、测试、编辑、启停、删除；改动先写入 `sources/sources.json`，点「立即重新生成」或等每周任务后发布。未设令牌时为只读。
- 删除会记入 `removed`，源库不会把已删接口重新抓回；`sources/feeds.json` 是一次性队列，抓取成功即清空。

## 部署

1. Fork 本仓库，在 Actions 启用工作流。
2. Settings → Pages：`Deploy from a branch`，分支 `main`、目录 `/ (root)`。
3. 仓库设为 Public；在管理页填入仅授权本仓库 `Contents`、`Actions` 读写的 fine-grained token。

订阅链接会自动使用你的用户名与仓库名。

## 免责声明

本项目只生成配置文本，不存储、不缓存、不代理、不分发任何音视频内容。接口由使用者录入，或来自使用者自行配置的第三方清单；本项目不拥有这些接口，不对其内容、版权、合法性与可用性作担保。使用风险自负，请确保符合所在地法律法规。
