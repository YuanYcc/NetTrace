# v0.1.0 验证记录

2026-12-22。以下结果可在 [持续集成记录](https://github.com/YuanYcc/NetTrace/actions) 和本仓库的验证代码中核对。

## 10 组指定客户端对照

[事先选定的案例和命中条件](gate.md) · [原始 Issue 与证据](client-sources.md) · [测试实现](../validation/clients_test.go) · [运行日志](https://github.com/YuanYcc/NetTrace/actions/runs/50988017123/job/157411576255)

在 Linux 隔离回环服务里，真实客户端先遇到指定错误，再修改关键条件使请求恢复。以下 10 组通过了对应的对照检查，超过预设的 8 组门槛。

| 组别 | 真实客户端故障 | NetTrace 缩小的范围 |
| --- | --- | --- |
| C01 | Git 指定了不存在的 CA 文件 | `cert_missing`，来源为 `http.sslCAInfo` |
| C02 | Node.js 选择 IPv6，服务仅监听 IPv4 | `ipv6_failed` |
| C03 | Requests 访问的主机名与证书不符 | `tls_hostname` |
| C04 | curl 将明文代理当作 HTTPS 代理 | `proxy_tls` |
| C05 | Node.js 启动后才设置额外 CA | `tls_untrusted` |
| C06 | Requests 预构建请求没有合并环境配置 | `tls_untrusted` |
| C07 | HTTPX 从环境读取了不可用的代理 | `proxy_refused`，直连仍可用 |
| C08 | Gorilla WebSocket 未带服务器需要的 Origin | `ws_auth`，普通请求有响应 |
| C09 | curl 的 CONNECT 请求被代理拒绝 | `proxy_tunnel`，状态 405 来自代理 |
| C10 | Node.js 收到的证书链缺少中间证书 | `tls_untrusted` |

**适用边界**　10/10 是指定故障机制的本地复现结果。没有复刻每条 Issue 的历史系统、软件版本和生产环境。C05、C06 显式模拟了探针信任库差异，C07 显式提供同一故障代理。仅凭探针不能判断客户端何时读取变量、使用哪一行代码或缺少哪一张证书。额外的 Node.js WebSocket 路径和 [G 组机制](cases.md) 不计入分母。未使用 Codex、Claude Code 的生产登录凭据做真实账号测试。

## 平台与实际进程

- [Windows 11 Enterprise ARM64](https://github.com/YuanYcc/NetTrace/actions/runs/50988017123/job/157411576141) 和 [Windows Server x64](https://github.com/YuanYcc/NetTrace/actions/runs/50988017123/job/157411576123) 启动原生 WebView2 桌面测试构建，核对启动、Go 绑定、观测倒计时、回环 204、脱敏 Markdown、示例和报告预览。Windows 11 x64 的个人电脑与真实企业策略仍需用户反馈。
- [实际 WSL 2](https://github.com/YuanYcc/NetTrace/actions/runs/50988017152/job/157411575849) 在 Windows Server 2025 上导入一次性 Alpine。相同地址下 Windows 收到 204，WSL 收到 403。另一次对照把两边的代理设为同一回环地址和端口，Windows 返回 200，WSL 在 TCP 阶段被拒绝。两边都能单独通知开始采样。验证结束检查临时助手已清除。
- [真实 Git TCP 连接](../validation/git_observation_test.go) 在回环服务里观测到 Git 进程，独立探针返回成功，实际仓库请求遭拒。此测试约束程序不能从 TCP 连接推断登录或请求成功。
- [界面测试](../frontend/tests/app.spec.ts) 用只允许本机测试地址的传输层连接真实 Go 会话，检查脱敏导出、停止、历史清空、设置、键盘、窗口尺寸、自动无障碍扫描和同服务记录对照。自动扫描不覆盖所有读屏软件行为。

## 自行复核

在 Linux 安装 Go、Git、curl、Node.js 24 和 Python 3。以下额外客户端验证命令在仓库根目录执行，安装依赖需联网，故障复现仅使用本地临时服务。

```sh
python3 -m venv .venv
. .venv/bin/activate
python3 -m pip install requests==2.32.5 httpx==0.28.1
npm ci --prefix validation --ignore-scripts
export NETTRACE_REQUESTS_PYTHON="$(command -v python3)"
go test -count=1 -race -tags clientcases -v ./...
```

WSL 测试只在专门的临时发行版运行。不要将工作流里的注销操作指向个人发行版。
