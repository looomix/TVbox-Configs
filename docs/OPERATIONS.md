# 运维指南

## 日常与手动命令

```bash
./bin/tvboxgen -report              # 查看 api/status.json 摘要
./bin/tvboxgen -why <名称|API>      # 查看单个源的判定过程，包含实时探测
./bin/tvboxgen -doctor              # 检查配置、Feed、直播与产物
./bin/tvboxgen -diff                # 查看相对上次发布的新增 / 恢复 / 失效 / 移除
./bin/tvboxgen -export out.csv      # 导出源状态为 CSV
./bin/tvboxgen -recheck-blacklisted # 重新探测已拉黑源并自动恢复
./bin/tvboxgen -prune-days 90       # 清理 90 天前的历史检查点
./bin/tvboxgen -rebuild             # 离线从 status + history 重建 api/
```

## 探测模型

- 状态：`ok`（目录有效）、`limited`（主机有响应但不可用 / 网络波动）、
  `down`（明确的 404/410 或连续 5xx）、`off`（用户停用）。
- 只有连续的 `down` 检查才会累计失败次数。`limited` 以 `limited:true` 记录，会中断连续失败但不计为失效。
- `-blacklist-after=3` 会在连续 3 次 `down` 检查后将源从订阅中移除；探测成功后自动恢复。`sources/overrides.json` 中的 `whitelisted` 与 `pinned` 源永远不会被自动拉黑。
- 直播源优先于视频源检查，占用运行预算的 1/8，确保直播验证不会被慢源挤占。
- `-verify-playback` 会为每个健康源抽样一个媒体链接。404/410 或损坏的 HLS 清单会把源降级为 `limited/playback_dead`；不确定的网络错误不会降级。
- `-region`（或 `TVBOX_REGION`）会把节点标签记录到逐源 `region` 及 `status.json.regions`。可在另一网络使用不同标签运行生成器，以补充该节点的汇总；手动运行时参考工作流的 `region` 输入。

## 评分公式

`score = uptime(55) + latency(15) + search(10) + catalogue(10) + playback(10)`，上限 100。
每个源的具体分项位于 `status.json.sources[].score_breakdown` 与
`healthy.json.sites[].score_breakdown`。置顶源排在分数排序之前。

## Feed 健康

`status.json.feeds[]` 记录 `status`（`ok`/`error`/`budget`/`quarantined`）、`failed_runs`
与 `quarantined`。连续失败 3 次后该 Feed 会被隔离 24 小时，随后重试。
`last_ok_at` 与 `stale` 表示最近一次成功抓取是否已超过 7 天。

## 产物与校验

- `status.json` 保持精简；完整检查历史位于 `history.json`。
- `manifest.json` 列出每个发布文件的大小与 SHA-256；`-verify-artifacts` 会校验这些内容并交叉核对 status 计数。
- `changes.json` 记录相对上次发布的源级变化；`feed.xml` 是更新通知的 Atom 订阅；`stats.json` 保留 90 天每日快照供看板使用。
- CI 会使用 `schemas/*.schema.json` 运行 `scripts/validate_schemas.py`。

## 监控与告警

- 当已验证源数量相比上次下降超过 20% 时，会向 `TVBOX_WEBHOOK_URL` 发送一条 JSON 消息。
- 当核心产物、直播源或 Feed 异常时，`-doctor` 会以非零状态退出，可接入任意调度系统。
- `web/` 中的静态看板会连同 `api/` 部署到 GitHub Pages，并读取 `status.json`、基于 `history` 的统计、`manifest.json` 与 `changes.json`。