# TVbox-Configs

[![CI](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/ci.yml)
[![Update](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml/badge.svg)](https://github.com/looomix/TVbox-Configs/actions/workflows/update.yml)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

聚合公开的视频源清单与 TVBox 配置，自动去重、逐个探测接口并发布多客户端配置。GitHub Actions 约每 15 天刷新一次 `api/`。

## 订阅链接（含镜像线路）

| 客户端 / 用途 | Raw | gh-proxy | jsDelivr | ghfast |
| :-- | :-- | :-- | :-- | :-- |
| TVBox / YSC | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json) |
| TVBox / YSC 精简版 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/lite/tvbox.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/lite/tvbox.json) |
| TVBox / YSC 多仓 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.txt) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt) |
| MoonTV / LunaTV | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/moontv.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json) |
| LibreTV / EchoTV | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/libretv.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/libretv.json) |
| OuonnkiTV / KVideo | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/list.json) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json) |
| 纯文本列表 | [链接](https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) | [链接](https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) | [链接](https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/sources.txt) | [链接](https://ghfast.top/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt) |
| 直播源（已内嵌到所有配置） | [链接](https://live.hacks.tools/tv/iptv4.txt) | - | - | - |

更多线路见 [api/mirror.json](api/mirror.json)。TVBox / YSC 使用方法：设置 → 配置地址，粘贴上方任意链接；YSC 需在仓库管理中启用导入的配置。

### 文档

- [客户端兼容性](docs/CLIENTS.md) · [运维指南](docs/OPERATIONS.md) · [输出格式](docs/FORMATS.md)
- [架构说明](docs/ARCHITECTURE.md) · [自建与命令行](docs/SELF_HOST.md) · [常见问题](docs/FAQ.md)
- [源健康看板](https://looomix.github.io/TVbox-Configs/) · [机器可读清单](api/manifest.json) · [Atom 更新订阅](api/feed.xml)

## 说明

- 本项目只是配置文本生成器，不存储、不代理任何音视频内容。详见 [免责声明](DISCLAIMER.md) / [English Disclaimer](DISCLAIMER_EN.md)、[贡献指南](CONTRIBUTING.md)、[安全策略](SECURITY.md)、[下架流程](docs/TAKEDOWN.md)。
- 许可证：[MIT](LICENSE)。