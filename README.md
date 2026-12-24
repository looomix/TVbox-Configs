# TVbox-Configs

自动探测公开的 TVBox 视频源，只把可用接口写入订阅配置，约每 15 天定时更新。

## 订阅地址

| 线路 | 地址 |
| :-- | :-- |
| GitHub Raw | `https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json` |
| gh-proxy 加速 | `https://gh-proxy.com/https://raw.githubusercontent.com/looomix/TVbox-Configs/main/api/tvbox.json` |
| jsDelivr 加速 | `https://cdn.jsdelivr.net/gh/looomix/TVbox-Configs@main/api/tvbox.json` |

TVBox / 影视仓使用方法：打开 **设置 → 配置地址**（影视仓在 **仓库管理**），粘贴上面任意一条链接并确认导入即可。

## 工作方式

- `sources.json`：源清单与直播源。
- `main.go`：读取清单，并发请求每个接口的 `ac=videolist&pg=1`，只保留返回有效影片列表的源，按延迟排序后生成 `api/tvbox.json`。
- `.github/workflows/update.yml`：约每 15 天自动运行一次并提交更新；也可在 Actions 页面手动触发。
- 如果本次没有任何可用源，程序会报错退出，不会用空配置覆盖已有订阅。

## 本地运行

```bash
go run .
```

只使用 Go 标准库，无第三方依赖。

## 说明

本项目仅生成配置文本，不托管、不代理任何音视频内容。详见 [免责声明](DISCLAIMER.md)（[English](DISCLAIMER_EN.md)）。