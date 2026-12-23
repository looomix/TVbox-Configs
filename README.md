# TVbox-Configs

[![CI](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml)
[![Update](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

聚合多个公开视频源清单与 TVBox 配置，去重、逐条探活并生成多客户端配置。GitHub Actions 约每 15 天自动更新一次，刷新 `api/`。

## 订阅链接（含镜像）

| 客户端 / 用途 | Raw | gh-proxy | jsDelivr | ghfast |
| :-- | :-- | :-- | :-- | :-- |
| TVBox / 影视仓 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) |
| TVBox 精简版 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/lite/tvbox.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) |
| TVBox 多仓 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.txt) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) |
| MoonTV / LunaTV | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/moontv.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) |
| LibreTV / EchoTV | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/libretv.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) |
| OuonnkiTV / KVideo | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/list.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) |
| 纯文本清单 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/sources.txt) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) |
| 直播源（已内置于全部配置） | [链接](https://live.hacks.tools/tv/iptv4.txt) | - | - | - |

其余镜像线路见 [api/mirror.json](api/mirror.json)。TVBox / 影视仓：设置 → 配置地址，粘贴任意一列链接；影视仓导入后在「仓库管理」中启用。

## 说明

- 上游包括资源组、puppet680 cms-config、25175 tvyuan，以及清单中的 TVBox 配置/源列表（完整列表见 [sources/feeds.json](sources/feeds.json)）；仅支持 CMS 的配置会被解析，纯 Spider/JS、插件或网页导航类配置不纳入探活发布。
- 仅探活通过（返回真实片单与可播链接）的源进入订阅；所有生成配置均内置上述直播源。
- 受限内容按来源分成两个互不混用的分组：标注为「18+」的源输出在 `api/18plus/`，标注为「成人」或 🔞 的源输出在 `api/adult/`（两者各含 `lite/` 精简版）；均不进入主配置或分类配置，本页不列出其订阅链接。
- 上游可通过 `group` 字段显式指定分组（`"group": "18+"` 或 `"group": "成人"`），也可由 `sources/groups.json` 的关键词规则自动归类；同一接口同时出现在多个上游时，18+ 优先于成人，成人优先于普通分类。
- 源配置在 [sources/](sources/)：`feeds.json` 上游、`overrides.json` 增删改、`groups.json` 分类规则、`live.json` 直播源。
- 项目是纯配置文本生成器，不存储、不代理任何音视频内容。详见 [免责声明](DISCLAIMER.md)、[参与贡献](CONTRIBUTING.md)、[自托管与 CLI](docs/SELF_HOST.md)。
- License: [MIT](LICENSE)。