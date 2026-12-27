# 参与 NetTrace

欢迎提交可复核的故障案例、修复、[适配器](docs/adapters.md)和[离线攻略](internal/guide/articles.json)。请用清楚的文字区分浏览器自述、独立探针和真实进程观测。

## 反馈问题

在 [Issues](https://github.com/YuanYcc/NetTrace/issues) 写明系统、版本、应用启动方式、希望看到的结果、实际现象和复现步骤。可以附上检查过的脱敏 Markdown。请删除域名、用户名、密钥、代理账号、路径和其他隐私信息，不要附整个环境变量列表或未处理的日志。

## 开发检查

```sh
go vet ./...
go test ./...
npm ci --prefix frontend
npm run build --prefix frontend
cd frontend
npx playwright install chromium
npm test
```

在仓库根目录执行 `npm run dev --prefix frontend` 可查看模拟界面。使用 `npm run screenshots --prefix frontend` 从已构建的前端和内置示例生成文档截图。请勿把本机诊断报告用作示例。

网络逻辑改动请补充本机回环的正常和故障对照，避免依赖真实网站、用户凭据或全局代理修改。更多验证方式见[测试记录](docs/validation.md)。提交前对 Go 文件运行 `gofmt`，确认没有提交本地配置和生成的二进制文件。

贡献采用仓库的 [MIT 许可证](LICENSE)。使用第三方素材时请注明来源和许可。

## 依赖和发布

更新 Go 或前端依赖时，请一并提交对应的 go.sum 或 package-lock.json，并在 PR 里说明兼容性变化。提交前在 Linux 运行 `go test -race ./...`。涉及 Windows 和 WSL 的改动还需在同一提交上运行 WSL 2 integration。

发布前确认 Checks 和 WSL 2 integration 均已通过。带预发布后缀的版本只应标为预发布，保持现有稳定版下载入口。若标签已存在，请核对原提交与校验清单，避免用主分支的新构建覆盖历史附件。
