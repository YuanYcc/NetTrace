# NetTrace

**浏览器能打开，为什么应用连不上？**

NetTrace 帮你对比直连、代理和不同运行环境的网络表现，区分独立探针、实际 TCP 连接和浏览器反馈。无需账号、AI 或攻略服务器。

本仓库正在构建 Windows 11 和 WSL 2 首个预览版本。当前 CLI 支持 Codex、Claude Code、Git 和自定义 HTTP(S) 服务。

## 从源码试用 CLI

需要 Go 1.26 或更新版本。下面的自检只访问临时回环服务。示例报告完全离线。

```sh
go run ./cmd/nettrace selftest
go run ./cmd/nettrace example --format md
go run ./cmd/nettrace guides --app git
```

实际检查会访问选定服务。请只测试你有权使用的目标。默认同时尝试直连和适用的代理，企业网络可通过 `--policy proxy` 限定为代理。

```sh
go run ./cmd/nettrace check --app codex --browser yes --watch 8
go run ./cmd/nettrace check --app git --target github.com --format md
go run ./cmd/nettrace check --help
```

报告默认隐藏目标源站。连接观测只记录同用户匹配进程的 TCP 状态和地址类别，不能证明域名、实际请求或登录成功。

## 验证与扩展

- [客户端验证计划](docs/gate.md) 和 [原始证据](docs/client-sources.md)
- [Windows 与 WSL 故障案例](docs/cases.md)
- [未来攻略服务接口](docs/guide-api.md)

`go test ./...` 运行不依赖外部站点的自动化测试。`go test -tags clientcases ./validation` 额外需要 Linux、Git、curl、Node.js、Python Requests 和 HTTPX。

[MIT 许可证](LICENSE)
