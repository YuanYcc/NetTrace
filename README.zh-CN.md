<div align="center">

<img src="build/windows/mark.png" alt="" width="72">

# NetTrace

**浏览器能打开，为什么应用连不上？**

对照 Windows 和 WSL 2、直连与代理，看看连接在哪一步出了问题。

[English](README.md) | 简体中文

[![检查](https://github.com/YuanYcc/NetTrace/actions/workflows/checks.yml/badge.svg)](https://github.com/YuanYcc/NetTrace/actions/workflows/checks.yml)
[![WSL 2](https://github.com/YuanYcc/NetTrace/actions/workflows/wsl.yml/badge.svg)](https://github.com/YuanYcc/NetTrace/actions/workflows/wsl.yml)
[![MIT](https://img.shields.io/badge/license-MIT-2563eb)](LICENSE)

### [下载 Windows 版 · x64](https://github.com/YuanYcc/NetTrace/releases/latest/download/NetTrace-windows-x64.exe)

[Windows ARM64](https://github.com/YuanYcc/NetTrace/releases/latest/download/NetTrace-windows-arm64.exe) · [完整压缩包、Linux 命令行和校验值](https://github.com/YuanYcc/NetTrace/releases/latest) · [反馈问题](https://github.com/YuanYcc/NetTrace/issues)

</div>

![NetTrace 首页，可以选择 Codex、Claude Code、Git 或自定义服务](docs/images/start.png)

## 源码版新增功能

- **开始前核对请求。** 选择应用和目标后，点「预览诊断计划」，确认直连或代理、WSL、WebSocket 和进程观测范围。打开预览不会发起诊断。
- **点选路径里的每一步。** 「查看示例 → 连接路径对照 → 耗时」会显示 Windows 和 WSL 的模拟结果。选中 WSL 的 TCP 失败格，查看代理连接被拒绝的说明、代码和本地攻略。
- **找出两次诊断的差异。** 在「诊断记录」搜索应用、域名或线索代码，点「对照」查看同一服务的另一份报告。「仅差异」包含所有变化，「双方实测」只显示两次都测过的探针步骤。
- **向开发者求助。** 在单份报告里选「导出报告 → 英文摘要」，检查内容后复制或保存为 Markdown。目标地址默认隐藏。

以上功能需从当前分支构建。已发布版本的下载链接保持不变。

## 第一次用

1. **下载后双击打开。** 大多数 Intel 和 AMD 电脑选 x64。骁龙等 Windows on Arm 电脑选 ARM64。不确定时看 Windows「设置 → 系统 → 系统信息 → 系统类型」。
2. **选中出问题的应用。** 看报错中的域名，确认「目标服务」和应用实际访问的地址一致。浏览器情况选「能打开」「打不开」或「不确定」。
3. **点「开始诊断」。** 看到重试提示后切回应用，重新连接一次。默认观测 8 秒，可在「诊断选项」里延长。问题发生在 WSL 里就先打开「对照 WSL 2」，选实际使用的发行版。
4. **看第一条建议。** 想比较另一个应用，点「换应用对照」。想向开发者求助，点「导出报告」，检查预览后复制 Markdown 或保存 JSON。

只想先看看效果可以点右上角的「查看示例」。示例不会检测设备，也不会进入诊断记录。

> [!IMPORTANT]
> 程序免安装，无需管理员权限。当前版本未做代码签名。请从本仓库下载，可用发行页的 `SHA256SUMS.txt` 核对，不要关闭系统防护。Windows 11 通常已带 [Microsoft Edge WebView2](https://developer.microsoft.com/microsoft-edge/webview2/)。企业网络若禁止直连，开始前直接在首页将路径策略选为「仅适用代理」。

## 能看出什么

> 试用 [v0.2.0 Preview 2](https://github.com/YuanYcc/NetTrace/releases/tag/v0.2.0-preview.2) 请在该预览页下载，并用同页的 SHA256SUMS.txt 核对文件。上方为稳定版。

> v0.2.0 源码候选版新增 SOCKS 目标 DNS 分离、WSL 更严格的对照证据、Git 仓库配置范围选择、同服务双记录对照。详见[双记录对照说明](docs/comparison.md)与[更新日志](CHANGELOG.md)、[候选版验证记录](docs/validation-v0.2.0.md)。

例如，Windows 访问同一个代理有响应，WSL 在建立 TCP 连接时被拒绝。可以先核对代理监听的地址、端口和 WSL 网络模式，暂时不用改 API 密钥。

<details>
<summary>展开查看内置的模拟报告</summary>

![模拟报告的耗时视图，选中的 WSL 2 代理 TCP 步骤在 2 毫秒后收到拒绝](docs/images/example.png)

</details>

| 证据 | 来源和含义 |
| --- | --- |
| 浏览器反馈 | 由你选择。NetTrace 不读取浏览器历史、Cookie 或登录状态。 |
| 独立探针 | 检查 DNS、TCP、代理、TLS 和匿名 HTTP。只有指定公开路径才额外检查 WebSocket 握手。 |
| 进程观测 | 在当前用户下，按进程名称和远端地址、端口匹配真实 TCP 连接。短连接、共享地址、改名或由 Node 启动的应用可能无法准确匹配。 |
| 配置线索 | 对照启动环境、Windows 手动代理、应用配置和 CA 文件状态。应用已运行的进程可能继承了其他设置。 |

**收到 HTTP 响应不能证明应用已经登录或请求成功。** 在[真实 Git 进程测试](validation/git_observation_test.go)里，探针收到 HTTP 200，Git 的仓库请求却被 403 拒绝。NetTrace 会分别展示探针和连接观测。自定义服务只运行探针与只读配置检查。

## 数据和隐私

- 无需注册、AI 接口或后台服务，不上传报告，不收集遥测。11 篇攻略可离线搜索。已预留[在线攻略接口](docs/guide-api.md)，当前没有服务器地址，也不会自动查询。
- 真实诊断会访问所选目标、适用代理和 DNS 服务。默认对比直连与适用代理。只测试有权访问的服务。SOCKS5 探针按 curl/libcurl 的本地目标 DNS 语义解析，SOCKS5H 把域名交给代理；不证明实际应用也采用该模式。匿名 `HEAD /` 不跟随重定向，普通网址会移除路径、参数和片段。可选 WebSocket 路径会发送到所选服务，请勿填写密钥或私有链接。
- 不抓包，不读取其他进程的命令行或环境变量，不自动修改代理、防火墙、证书和应用配置。启用 WSL 对照时会在所选发行版中运行随程序附带的临时助手。
- 诊断记录只在内存里保留最近 12 条。退出即清空，偏好设置保留。报告默认隐藏目标地址，不包含代理地址、凭据、文件路径、PID、WSL 发行版名称或 WebSocket 路径。分享前请检查内容。

## FAQ 常见问题

### Unable to connect to API

网页能打开，API 却无法连接，可能是因为两者使用了不同的域名、代理配置、证书信任库或身份验证方式。

建议先核对错误提示中的实际 API 域名，然后使用 NetTrace 对比直连和代理路径，检查 DNS、TCP 和 TLS 是否正常。

如果收到 HTTP 401 或 403，说明已经收到 HTTP 响应，仍需进一步检查身份验证和访问权限。

### Reconnecting 5/5

Codex 等应用反复重连，即使普通 HTTPS 请求正常，WebSocket 握手仍可能失败。

常见原因包括代理不支持 WebSocket、证书配置异常、网络超时，以及不同启动方式继承了不同的代理变量。

建议对比各条连接路径。如果知道服务公开的 WebSocket 入口，可以在诊断选项中填写对应路径进行验证。

### WSL 里连不上本机代理

Windows 上代理正常，但 WSL 2 中提示连接被拒绝，可能与回环地址和虚拟网络隔离有关。

在 NAT 网络模式下，WSL 内的 127.0.0.1 通常指向 Linux 环境自身。

打开 NetTrace 的「对照 WSL 2」选项，选择对应发行版，比较两边的代理连接结果，并检查代理监听地址、端口和网络模式。

请勿为了排查问题直接关闭防火墙或将代理暴露给整个局域网。

## 命令行

从[发行页](https://github.com/YuanYcc/NetTrace/releases/latest)下载 Windows 完整 ZIP 并解压，在解压目录打开 PowerShell。单独下载的桌面版无需这些命令。

```powershell
.\cli\nettrace.exe selftest
.\cli\nettrace.exe apps
.\cli\nettrace.exe check --app codex --browser yes --watch 8
.\cli\nettrace.exe check --app claude --wsl --policy proxy
.\cli\nettrace.exe check --app git --target github.com --repo C:\path\to\repo --launch-context terminal --format md --out NetTrace-report.md
.\cli\nettrace.exe guides --target github.com --topic tls
.\cli\nettrace.exe check --help
```

Linux 或 WSL 内使用对应架构的 `tar.gz`，将上面命令里的程序名换成 `./nettrace`。`--wsl` 和 `--distro` 只用于 Windows 版。Git 适配 HTTP(S)，SSH 不在本版范围内。

`check` 返回 `0` 表示至少一条路径收到 HTTP 响应，包括网站的 4xx 或 5xx。`1` 表示没有这样的响应，`2` 为参数或文件错误，`130` 表示中断。可用 `--format json` 检查各步骤，`--show-host` 显式包含目标源站。

用源码版试读英文摘要，可在仓库根目录执行 `go run ./cmd/nettrace example --format brief`。示例不访问网络。`check` 和 `selftest` 也支持 `--format brief`。

## 从源码构建

需要 Go 1.26+。构建桌面包另需 Node.js 24、npm 和 Python 3.10+。在仓库根目录执行以下命令，Windows 上可用 `python` 代替 `python3`。

```sh
go run ./cmd/nettrace selftest
go test ./...
python3 scripts/build.py --arch all
```

输出到 `release/`。只需 x64 时可以省略 `--arch all`。`npm run dev --prefix frontend` 用于调试界面，始终使用标注过的模拟数据。

## 验证与贡献

根据 [10 个公开 Issue](docs/gate.md) 的已知条件，使用 Git、Node.js、curl、Requests、HTTPX 和 Gorilla WebSocket 在隔离环境复现并恢复故障。10 组客户端对照均通过。该结果验证的是这些指定条件，不能推算真实用户的诊断准确率。

[验证记录](docs/validation.md) · [原始 Issue 证据](docs/client-sources.md) · [跨环境案例](docs/cases.md) · [贡献指南](CONTRIBUTING.md) · [适配器说明](docs/adapters.md)

## 许可

以 [MIT](LICENSE) 开源。程序内「设置 → 开源许可证与第三方声明」和完整包附有依赖许可。各应用名称和商标归其权利人所有，项目与这些应用的厂商无隶属关系。
