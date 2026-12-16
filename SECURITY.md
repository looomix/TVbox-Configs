# 安全策略

## 支持范围

此策略覆盖 `cmd/`、`internal/` 源码、GitHub Actions 工作流以及生成的配置文本。单个第三方站点自身的安全问题请直接联系该站点。

## 报告漏洞

请使用 GitHub 仓库的 **Security → Report a vulnerability**（Private Vulnerability Reporting）私下提交，不要开公开 Issue。请在报告中包含：

- 受影响的版本 / commit 与复现步骤；
- 影响说明（例如 SSRF 绕过、命令注入、供应链风险）；
- 如有可能，附最小修复建议。

维护者会尽快确认，并在修复发布后致谢（如你愿意）。

## 已内置的防护

- **SSRF 防护**：`internal/safehttp` 在拨号时解析 DNS 并拒绝回环、私有、CGNAT、链路本地、组播、未指定地址（含 `169.254.169.254` 元数据地址）；重定向每一跳都会重新校验；协议仅允许 `http`/`https`。仅测试代码显式放行回环地址。
- **资源限制**：上游清单/直播源响应体上限 4 MiB / 2 MiB；探活响应上限 2 MiB；重定向最多 5 跳。
- **输入净化**：解析阶段丢弃 Spider/插件源（type 3/4、`csp_`、jar），发布前统一清理名称中的控制字符与分隔符，限制别名数量。
- **最小权限**：工作流默认 `permissions: read-only`（更新工作流仅需 `contents: write`）；不持久化 PAT；发布 URL 全部为公开无凭据链接。
- **供应链**：依赖为空（纯标准库）；提供 Dependabot、CI 门禁与 Release 校验和。

## 不在范围内

- 第三方视频源的内容合法性、可用性与地区限制；
- 用户自行修改 `sources/overrides.json` 或分叉部署后引入的风险；
- 通过非官方镜像（gh-proxy / jsDelivr）访问公开文件时的中间链路问题。