## 改动内容

<!-- 说明改了什么、为什么改。 -->

## 检查清单

- [ ] 已运行 `gofmt -w cmd internal` 与 `go test ./...`
- [ ] 新增/修改了上游源或分类规则时，优先编辑 `sources/overrides.json` / `sources/groups.json`，而不是手改 `sources/sources.json`
- [ ] 未引入内网地址、私有接口或 jar 插件源
- [ ] 文档 / README 保持精简，未把成人目录链接写进 README
- [ ] 若改变输出格式，已补充或更新对应测试与 `docs/FORMATS.md`