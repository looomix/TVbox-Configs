# 贡献指南

感谢参与改进 TVbox-Configs。请先阅读 [README](README.md)、[行为准则](CODE_OF_CONDUCT.md) 与 [安全策略](SECURITY.md)。

## 常见贡献方式

1. **推荐源**：在 `sources/overrides.json` 的 `sources` 中新增条目，或通过 Issue 模板提交。
2. **修复 / 停用 / 置顶 / 加白源**：编辑 `sources/overrides.json`：
   - `patch` 可按 `api` 修改 `name`、`group`、`note`、`enabled`、`whitelist` 或 `pin`；
   - `blocked` 永久移除某个接口；
   - `whitelisted` 防止源被自动拉黑；
   - `pinned` 让源保持在优先级最前。
3. **调整分类**：编辑 `sources/groups.json` 中的 `keywords` / `categories`。受限分组 `成人` 与 `18+` 始终优先于普通分组。
4. **直播源**：编辑 `sources/live.json`；所有生成的配置都会自动内嵌已启用的直播源。
5. **上游 Feed**：编辑 `sources/feeds.json`；`persistent: true` 表示每次运行都抓取，否则为一次性导入。添加 `"group": "18+"` 或 `"group": "成人"` 可将整个 Feed 固定到受限分桶。

> 请勿直接编辑 `sources/sources.json`：它是每次运行合并后的输出。`api/` 同理，均由 Actions 生成。

## 本地开发

```bash
go test ./...
go vet ./...
go build -o bin/tvboxgen ./cmd/tvboxgen
./bin/tvboxgen -feed-only        # 仅合并上游 Feed
./bin/tvboxgen -force            # 全量抓取 + 探测 + 生成
./bin/tvboxgen -rebuild          # 离线从 status/history 重建 api/
./bin/tvboxgen -doctor           # 检查配置、Feed、直播与产物健康度
./bin/tvboxgen -diff             # 查看最近新增/恢复/失效的源
./bin/tvboxgen -verify-artifacts # 校验 manifest 校验和与 JSON 文件
python3 scripts/validate_schemas.py
```

要求 Go 1.23+，仅使用标准库。提交前请运行 `gofmt -w cmd internal` 并确保 `go test ./...` 通过。

## 合并标准

- 不允许私网、回环或元数据地址，也不接受依赖 jar 插件或私有登录的源。
- 仅探测通用 CMS JSON/XML 接口；禁止伪造成功率或绕过探测。
- README 保持精简；不要在 README 中放入 `api/18plus/` 或 `api/adult/` 等受限目录链接。
- 修改输出格式时，请同步更新 `docs/FORMATS.md`、schemas、测试与 `CHANGELOG.md`。
- 面向用户的文档、界面、工作流提示与生成说明统一使用中文（法律免责声明保持中英双语）。

## 提交与发布

- 变更通过 PR 合入 main；CI 必须通过（gofmt、vet、staticcheck、govulncheck、race 测试、构建、产物/schema 校验）。
- 维护者推送 `v*` 标签即可触发发布工作流：生成多平台二进制与 `SHA256SUMS.txt`。
- 安全漏洞请通过 GitHub 私密漏洞报告（Private Vulnerability Reporting）提交。