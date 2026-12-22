# 添加应用适配器

[内置列表](../internal/adapter/adapter.go) 里的 `Spec` 定义一个应用。每个适配器随程序编译，当前不加载外部脚本或插件。新适配器可以从一个默认服务和一个精确进程名开始。

```go
{
    ID: "sample", Name: "示例应用",
    Targets: []string{"api.example.com"},
    Processes: []string{"sample-client"},
    CAKeys: []string{"SSL_CERT_FILE"},
},
```

| 项目 | 约定 |
| --- | --- |
| ID 和名称 | ID 使用稳定的小写标识符，供 CLI、报告、客户端和攻略关联。 |
| Targets | 只列出可公开的服务地址。首项是默认值，发送请求前用户可以修改。 |
| Processes | 使用精确的可执行文件名。Windows 自动处理大小写和 `.exe`。避免把所有 `node` 或 `python` 进程算作某个应用。留空可关闭观测。 |
| CAKeys | 仅读指定环境变量。只记录配置项名称和文件是否可用。 |
| Inspect | 可选的本地只读函数。参照 [Git 和 Claude Code](../internal/adapter/apps.go)。限制超时和读取体积，不执行项目脚本，不发起网络请求。 |

1. 在 `Builtins` 注册。通过 `Snapshot.add` 登记代理来源和例外状态，`Snapshot.cert` 登记证书状态。`Candidates` 仅供内存中的探针使用，不能序列化。禁止把配置值、令牌、原始异常或路径放入 `Facts`。
2. 新的来源或状态码需同步 [WSL 输出校验](../internal/wsl/bridge.go)、[报告](../internal/report/report.go)、[判断规则](../internal/engine/analyze.go) 和前端文案。WSL 回传只接受已登记的名称和代码。
3. 更新 [前端类型](../frontend/src/types.ts)、[图标](../frontend/src/common.tsx)、首页排版和 [离线攻略](../internal/guide/articles.json)。补上命令行说明和新图标的许可。
4. 用临时配置、回环服务和独立进程验证成功、故障、配置缺失、取消、没有匹配进程和分享脱敏。覆盖 WSL 前后以及界面键盘交互，确保新应用不会被误报为已登录。

现有 Git 适配器按当前工作目录查询 `git config --get-urlmatch`。要看仓库级设置，请在对应仓库中启动 CLI。Claude Code 仅读取用户级 `settings.json` 中的网络相关设置。Codex 检查启动环境、CA 配置和匹配的 TCP 状态。适配器都无法替代应用自身的业务日志。
