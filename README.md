# TVbox-Configs

[![CI](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml)
[![Update](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

聚合公开视频源清单，去重、逐条探活并生成多客户端配置。GitHub Actions 每日轻量巡检、每 15 天全量深检，自动刷新 `api/`。

## 订阅链接

| 客户端 / 用途 | 链接 |
| :-- | :-- |
| TVBox / 影视仓 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json |
| TVBox / 影视仓 精简版 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json |
| TVBox / 影视仓 多仓 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt |
| MoonTV / LunaTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json |
| LibreTV / EchoTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json |
| OuonnkiTV / KVideo | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json |
| 纯文本清单 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt |
| 直播源（已内置于全部配置） | https://live.hacks.tools/tv/iptv4.txt |

`raw.githubusercontent.com` 无法访问时，在链接前加 `https://gh-proxy.com/`，或改用 `https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json`（其余文件同理）。全部线路见 [api/mirror.json](api/mirror.json)。

TVBox / 影视仓：设置 → 配置地址，粘贴链接；影视仓导入后在「仓库管理」中启用。

## 说明

- 仅探活通过（返回真实片单与可播链接）的源进入订阅；所有生成配置均内置上述直播源。
- 标注为「成人」或 🔞 的源单独输出在 `api/adult/`（另含 `lite/`），本页不列出其链接。
- 源配置在 [sources/](sources/)：`feeds.json` 上游、`overrides.json` 增删改、`groups.json` 分类规则、`live.json` 直播源。
- 项目是纯配置文本生成器，不存储、不代理任何音视频内容。详见 [免责声明](DISCLAIMER.md)、[参与贡献](CONTRIBUTING.md)、[自托管与 CLI](docs/SELF_HOST.md)。
- License: [MIT](LICENSE)。