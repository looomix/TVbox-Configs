# TVbox-Configs

自动抓取上游公开源链接，逐个测试后生成自己的 TVBox 订阅配置，约每 15 天定时更新。

## 订阅地址

| 线路 | 地址 |
| :-- | :-- |
| GitHub Raw | `https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json` |
| gh-proxy 加速 | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json` |
| jsDelivr 加速 | `https://cdn.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json` |

TVBox / 影视仓使用方法：打开 **设置 → 配置地址**（影视仓在 **仓库管理**），粘贴上面任意一条链接并确认导入即可。

## 工作方式

1. 从 `sources.json` 的 `feeds` 列表抓取上游源链接（支持 JSON 配置、`api_site` 映射、`名称|API` / `名称,API` 文本与 Base64 内容；GitHub raw 抓取失败时自动回退 jsDelivr 和 gh-proxy）。
2. 解析并合并 `feeds` 与手工补充的 `extra`，清洗接口地址、去重并过滤插件源与受限内容。
3. 并发请求每个接口的 `ac=videolist&pg=1`，只保留真正返回有效影片列表的源。
4. 按响应延迟排序，取最快的前 80 个源加上 `lives` 中的直播源，生成 `api/tvbox.json`。

`.github/workflows/update.yml` 约每 15 天自动运行一次并提交更新（也可在 Actions 页面手动触发）。如果本次没有任何可用源，程序会报错退出，不会用空配置覆盖已有订阅。

## 本地运行

```bash
go run .
```

只使用 Go 标准库，无第三方依赖。修改 `sources.json` 即可增减上游链接或手工补充源。

## 说明

本项目仅生成配置文本，不托管、不代理任何音视频内容。详见 [免责声明](DISCLAIMER.md)（[English](DISCLAIMER_EN.md)）。