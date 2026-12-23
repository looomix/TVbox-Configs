# 参与贡献

感谢你愿意改进 TVbox-Configs。开始前请先阅读 [README](README.md)、[行为准则](CODE_OF_CONDUCT.md) 和 [安全策略](SECURITY.md)。

## 最常用的贡献方式

1. **推荐新源**：在 `sources/overrides.json` 的 `sources` 数组添加条目，或通过 Issue 模板提交。
2. **修正/禁用源**：在 `sources/overrides.json` 的 `patch` 中按 `api` 修改名称、分组、备注或 `enabled`；整条屏蔽用 `blocked`（支持 API 或归一化 key）。
3. **调整分类**：编辑 `sources/groups.json` 的 `keywords` / `categories`；受限分组 `成人`、`18+` 始终优先于普通分组匹配。
4. **直播源**：编辑 `sources/live.json`。所有生成的配置都会自动带上其中启用的直播源。
5. **上游清单**：编辑 `sources/feeds.json`；`persistent: true` 表示每次运行都抓取，否则视为一次性导入队列。需要把整个清单固定到受限分组时，给该 feed 增加 `"group": "18+"` 或 `"group": "成人"`。

> 不要直接手改 `sources/sources.json`——它是每次运行的合并结果，可能被自动刷新覆盖；`api/` 同理，由 Actions 生成。

## 本地开发

```bash
go test ./...
go vet ./...
go build -o bin/tvboxgen ./cmd/tvboxgen
./bin/tvboxgen -feed-only        # 只合并上游清单
./bin/tvboxgen -force            # 完整抓取 + 探活 + 生成
```

要求 Go 1.23+，项目仅使用标准库。提交前请运行 `gofmt -w cmd internal` 并确保 `go test ./...` 通过。

## 合并标准

- 不引入内网/回环/元数据地址，不引入需要 jar 插件或私有登录的源。
- 只做广义 CMS JSON/XML 探活；不要为了「好看」伪造可用率或绕过探活。
- README 保持精简；受限目录 `api/18plus/`、`api/adult/` 的链接不写进 README。
- 改变输出格式时同步更新 `docs/FORMATS.md`、相关测试和 `CHANGELOG.md`。

## 提交与发布

- 主分支保护下通过 PR 合并，CI 必须通过（gofmt / vet / test -race / build）。
- 维护者打 `v*` 标签会触发 Release 工作流构建多平台二进制并生成 `SHA256SUMS.txt`。
- 安全漏洞请通过 GitHub Private Vulnerability Reporting 私下报告。