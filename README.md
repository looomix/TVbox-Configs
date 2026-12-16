# TVbox-Configs

聚合多个公开视频源清单，去重并逐条探活，仅发布**可用源**。GitHub Actions 每 15 天自动更新。

## 订阅链接

| 客户端 | 订阅地址 |
| :-- | :-- |
| TVBox / 影视仓 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json |
| TVBox / 影视仓 多仓 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.txt |
| MoonTV / LunaTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/moontv.json |
| OuonnkiTV / KVideo / LibreTV | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/list.json |
| 纯文本清单 | https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/sources.txt |

`raw.githubusercontent.com` 无法访问时，在地址前加 `https://gh-proxy.com/` 或 `https://ghfast.top/`。

TVBox / 影视仓：设置 → 配置地址，粘贴 `api/tvbox.json` 的链接；影视仓导入后在「仓库管理」中启用。

## 说明

- 仅探活通过（返回真实片单与可播链接）的源进入订阅；标注为「成人」或 🔞 的源单独输出在 `api/adult/` 目录，本页不列出其链接。
- 上游清单维护在 `sources/feeds.json`，每次运行自动抓取、去重、探活并重新生成 `api/` 下全部文件：[tvbox.json](api/tvbox.json)、[moontv.json](api/moontv.json)、[list.json](api/list.json)、[sources.txt](api/sources.txt)、[healthy.json](api/healthy.json)。
- 项目是配置文本生成器，不存储、不代理任何音视频内容。使用前请阅读 [免责声明](DISCLAIMER.md)（[English](DISCLAIMER_EN.md)）。