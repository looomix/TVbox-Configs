# 常见问题

## 应该使用哪个订阅链接？

- TVBox / YSC：`api/tvbox.json`；追求稳定性可使用 `api/lite/tvbox.json`。
- 多仓 / 仅支持 TXT 的客户端：`api/tvbox.txt`。
- MoonTV / LunaTV：`api/moontv.json`；文本订阅：`api/base58/moontv.txt`。
- LibreTV / EchoTV：`api/libretv.json`。
- OuonnkiTV / KVideo：`api/list.json`。

每个配置都会内嵌直播源 `https://live.hacks.tools/tv/iptv4.txt`，会出现在客户端的电视直播 / TV 栏目中。健康看板由 GitHub Pages 从 `web/` 目录发布。

## 为什么源数量比上游少？

只有探测返回真实目录且包含可播放链接（`state=ok`）的源才会被发布。HTML 页面、空列表、403 响应、超时以及仅支持插件的 jar 源会保留在 `status.json` 中，状态为 `unverified` 或 `down`，不会进入任何订阅。可运行 `./bin/tvboxgen -why <名称或API>` 查看判定过程，包括评分明细、标签和播放验证结果。

## 为什么某个源今天能用、明天就消失了？

连续 3 次 `down` 检查（`-blacklist-after=3`）会触发自动拉黑并将该源从订阅中移除；探测重新成功后会自动恢复。短暂的 `limited` 结果（超时、DNS、反爬）不会计入连续失败。手动控制项位于 `sources/overrides.json`：

```json
{
  "version": 1,
  "blocked": ["example.com/api.php/provide/vod"],
  "whitelisted": ["https://stable.example.com/api.php/provide/vod"],
  "pinned": ["https://fast.example.com/api.php/provide/vod"],
  "sources": [],
  "patch": [
    { "api": "https://example.com/api.php/provide/vod", "name": "新名称", "group": "动漫", "enabled": true }
  ]
}
```

- `blocked` — 永不发布该接口。
- `whitelisted` — 永不自动拉黑，即使延迟不达标。
- `pinned` — 始终排在优先级最前。
- `sources` — 直接新增一个接口。
- `patch` — 按 `api` 重命名、改分组、停用、加白或置顶已有接口。

## 18+ 与成人分桶在哪里？

它们使用独立目录，永远不会出现在综合配置或分类配置中：

- `api/18plus/` 与 `api/18plus/lite/` — 通过 `group: "18+"` 显式指定的 Feed（例如 “TVBox 18+ API” 上游）。
- `api/adult/` 与 `api/adult/lite/` — 命中成人关键词规则、带有 🔞 或 `isAdult=true` 的源。

同一接口出现在多个上游时，优先级为 `18+` > `成人` > 综合，因此受限源不会泄漏到综合列表。两个分桶使用相同的探测与评分规则；README 不列出它们的链接，可自行根据 `api/18plus/tvbox.json` 或 `api/adult/tvbox.json` 拼出地址。

## `raw.githubusercontent.com` 无法访问

在链接前加上 `https://gh-proxy.com/`，或使用
`https://gcore.jsdelivr.net/gh/looomix/TVbox-Configs@main/<文件>`。`api/mirror.json` 列出了每个文件的全部线路，`api/index.json` 按实测速度排序。Fork 后请把 `looomix/TVbox-Configs` 换成自己的 `owner/repo`。

## 如何新增源、调整分类或添加直播源？

编辑 `sources/overrides.json`、`sources/groups.json` 或 `sources/live.json` 并提交 PR。Actions 会检测到这些文件新于 `api/status.json`，并自动重新生成。字段说明见 [贡献指南](../CONTRIBUTING.md)。

## 项目会发布 GitHub Pages 站点吗？

会。`web/` 中的只读健康看板由 `.github/workflows/pages.yml` 与 `api/` 一同部署。订阅链接仍使用 raw/gh-proxy/jsDelivr；Pages 站点仅用于状态展示。

## 免责声明

本项目仅聚合和探测公开的 API 文本，不存储、不代理、不转码任何音视频内容。使用前请阅读 [免责声明](../DISCLAIMER.md)（[English](../DISCLAIMER_EN.md)）。