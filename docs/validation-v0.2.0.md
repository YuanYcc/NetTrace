# NetTrace v0.2.0 本地候选验证 / Local candidate verification

本报告记录 2026-12-24 的候选验证；对应提交 `7207600` 已推送并发布为 `v0.2.0-preview.1` 预发布版本（当时带有 `[skip ci]`，未触发 GitHub Actions）。历史 v0.1.0 真机证据见 [validation.md](validation.md)，不能当成 v0.2.0 的真机证据。

基线 commit：`20d0691006f03e2ced859fb821ba22e5291c5d39`。随后的 `v0.2.0-preview.2` 修复分支通过 GitHub Actions CI 进行验证。

## 已实测通过 / Passed

环境：Linux amd64, Go 1.26.11, Node.js 24.24.0。真实客户端回环测试使用本机 Git、curl、Node.js、Requests 2.32.3（不同于原 CI 锁定的 2.32.5）、HTTPX 0.28.1。浏览器测试使用本机 Chromium 和实际编译的 Go 诊断服务，仅访问隔离回环端点。

| 验证 | 实际结果 |
| --- | --- |
| `go vet ./...` | PASS |
| `go test -count=1 -race -tags clientcases -v ./...` | 53 个顶层测试 + 28 个子测试通过；无 race 报告 |
| C01–C10 客户端对照 | 10/10 通过，并通过附加 Node WebSocket 与真实 Git TCP 观察案例 |
| CLI `version` / `selftest --format json` | 0.2.0 / 匿名回环 HTTP 204，报告默认隐藏目标 |
| `npm run build --prefix frontend` | TypeScript 和 Vite 构建成功 |
| `npm test --prefix frontend` | 8/8 通过，覆盖同源真实双记录对照、中/英文 Markdown 与 JSON 导出脱敏、代理策略、Git 路径不持久化、取消、报告示例、窗口尺寸及 WCAG 自动扫描 |
| 手动发布门禁的 JSON 判断 | 本地合成 5 组状态均通过：本提交成功放行；不同提交、正在运行、失败、缺记录拒绝 |

环境中通过 `GOFLAGS=-buildvcs=false` 避免本地多工作树的 VCS 元数据获取影响测试；临时 Linux WSL 测试助手也使用相同设置。该设置不改变探针或测试断言。

## 新增回归 / Additional regressions

- SOCKS5 本地解析目标 IPv4/IPv6；本地失败/超时不回退其他 DNS 模式；SOCKS5H 在本地解析失败条件下仍将域名交给代理；IP 字面值不解析。隔离 SOCKS 服务只接受无认证握手，不连接真实目标。目标 HTTP Host 保持不变，报告没有地址或凭据。
- 两端代理同坏、Windows 另一路成功、Windows 非回环代理成功以及同类回环代理成功等 WSL 对照；前几种不会误报特定宿主回环差异。
- WSL 探针缺失、发行版不可用、启动失败、异常退出、非法回传、超时以及敏感字段拒绝；宿主 Git 仓库路径不得进入 WSL 请求或报告。
- 两次 TLS 错误码被区分；延迟变化不是差异；未测路径不得称为已配对实测；SOCKS 目标 DNS 字段进入双记录对照。
- 从两个独立临时 Git 仓库按上下文读取适用配置；仅代理且无适用代理时不会回退直连。

首轮整合时，旧示例 Windows 系统代理与 WSL 环境代理不满足新的严格同类条件；已修正示例的合成证据，并在保留原验收断言后通过整体验证。临时 Linux 测试助手的 VCS 元数据构建失败也已修正。

## 尚未验证 / Not yet verified

- Windows x64/ARM64 原生 WebView2 启动、真实文件选择窗口、剪贴板和真实 WSL 2 仍需实际 Windows 复验。Linux 交叉编译、浏览器验证和隔离 Linux 助手均不能代替这些测试。
- 新发版工作流的真实 Windows ZIP 启动检查未运行；需要维护者自行决定何时执行已配置的实际 runner。该流程不会主动触发另一条 CI。
- 主图形界面和普通单记录报告仍以简体中文为主；双记录导出增加英文选项。自动无障碍扫描不意味着覆盖所有读屏软件行为。
- 未使用真实 Codex/Claude 等账号或生产服务验证任何登录；`v0.2.0-preview.1` 为预发布版本，未替换 `v0.1.0` 正式版本，原生 Windows / WSL 2 验证需通过 GitHub Actions CI 完成。
