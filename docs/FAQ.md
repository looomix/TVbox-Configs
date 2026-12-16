# 常见问题

## 订阅链接怎么选？

- TVBox / 影视仓：`api/tvbox.json`；想更稳定可选 `api/lite/tvbox.json`。
- 多仓 / 只支持 TXT 导入：`api/tvbox.txt`。
- MoonTV / LunaTV：`api/moontv.json`；纯文本订阅可用 `api/base58/moontv.txt`。
- LibreTV / EchoTV：`api/libretv.json`。
- OuonnkiTV / KVideo：`api/list.json`（或 `ouonnkitv.json`、`kvideo.json`）。

所有配置都内置直播源 `https://live.hacks.tools/tv/iptv4.txt`，可在客户端直播/电视入口查看。

## 为什么源数量比上游少？

只有探活返回真实片单且包含可播链接（`state=ok`）的源才会发布。上游返回 HTML、空列表、403、超时或只有插件 jar 的条目都会停留在 `status.json` 的 `unverified`/`down` 中，不会进入订阅。可用 `./bin/tvboxgen -why <名称或API>` 查看原因。

## 为什么某个源今天能用、明天消失了？

连续 3 次检查失败（`-blacklist-after=3`）会触发自动黑名单并从订阅中剔除；探活恢复后自动回归。可用 `sources/overrides.json` 的 `patch` 设置 `"enabled": false` 永久下线，或屏蔽整个接口：

```json
{
  "version": 1,
  "blocked": ["example.com/api.php/provide/vod"],
  "sources": [],
  "patch": [{ "api": "https://example.com/api.php/provide/vod", "name": "新名字", "group": "动漫" }]
}
```

## 成人分组在哪？

`api/adult/`（完整版）与 `api/adult/lite/`（精简版），与普通订阅使用同样的探活和评分规则，但不在 README 中列出链接，也不混入普通配置。可通过 `api/adult/tvbox.json` 直接构造你需要的订阅地址。

## raw.githubusercontent.com 打不开怎么办？

在链接前加 `https://gh-proxy.com/`，或使用 `https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/<文件>`。`api/mirror.json` 列出了每个文件的全部线路，`api/index.json` 按最近一次实测速度排序。分叉仓库请把 `looomix/TVbox-Configs` 换成自己的 `owner/repo`。

## 我想加源/改分类/加直播源

修改 `sources/overrides.json`、`sources/groups.json`、`sources/live.json` 后提交 PR。Actions 检测到这些文件比 `api/status.json` 新会自动全量生成。详细字段见 [参与贡献](../CONTRIBUTING.md)。

## 项目会生成 GitHub Pages 吗？

不会。本项目已移除 `.github.io` 链接与静态站点，仅输出 GitHub 上的配置文本和原始文件链接。

## 免责声明

本项目只聚合和探测公开接口文本，不存储、不代理、不转码任何音视频内容。使用前请阅读 [中文免责声明](../DISCLAIMER.md) / [English](../DISCLAIMER_EN.md)。