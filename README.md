<div align="center">

<img src="build/windows/mark.png" width="88" alt="NetTrace">

# NetTrace

### Your browser works. Why can't your app connect?

Open-source network diagnostics for Windows and WSL 2.

**Free · Local-first · No telemetry · No account required**

English | [简体中文](README.zh-CN.md)

[![License](https://img.shields.io/github/license/YuanYcc/NetTrace)](LICENSE)
[![Release](https://img.shields.io/github/v/release/YuanYcc/NetTrace)](https://github.com/YuanYcc/NetTrace/releases/latest)
[![Build](https://github.com/YuanYcc/NetTrace/actions/workflows/checks.yml/badge.svg)](https://github.com/YuanYcc/NetTrace/actions)
[![Platform](https://img.shields.io/badge/platform-Windows%2011%20%7C%20WSL%202-blue)](https://github.com/YuanYcc/NetTrace/releases/latest)

### [⬇ Download for Windows](https://github.com/YuanYcc/NetTrace/releases/latest/download/NetTrace-windows-x64.exe)

[Windows ARM64](https://github.com/YuanYcc/NetTrace/releases/latest/download/NetTrace-windows-arm64.exe) · [All Downloads](https://github.com/YuanYcc/NetTrace/releases/latest) · [Report an Issue](https://github.com/YuanYcc/NetTrace/issues)

</div>

---

## The problem

You can open ChatGPT in your browser, but Codex keeps reconnecting.

Claude Code works inside your IDE, but fails in your terminal.

GitHub loads perfectly, but `git clone` fails.

Everything works on Windows, but nothing connects inside WSL.

Same computer. Same network. Different results.

NetTrace helps you identify where those differences come from.

![NetTrace desktop interface](docs/images/start.png)

## New in the source build

- **Preview a run** to review the target, route policy, WSL, WebSocket and observation settings before any checks start.
- **Open the [example report](#example-diagnosis)** with 查看示例. Switch between status and timing, then select a cell for its explanation, code and offline guide.
- **Search this session** by app, service or finding code. Compare two runs of the same origin and narrow the table to changed facts or steps measured in both runs.
- **Share an English support brief** from the single-report export dialog. The Markdown attachment hides the target by default. Try `go run ./cmd/nettrace example --format brief` offline from the repository root.

Build this branch to try these changes. The release downloads above are unchanged.

## Features

> Test [v0.2.0 Preview 2](https://github.com/YuanYcc/NetTrace/releases/tag/v0.2.0-preview.2) separately from the stable downloads above. Verify files against the SHA256SUMS.txt attached to that preview.

> The v0.2.0 source candidate strengthens SOCKS DNS diagnostics and WSL evidence, allows explicit Git repository scope and supports two-record comparison exports. See [comparison and privacy boundaries](docs/comparison.md) and [changelog](CHANGELOG.md), and [candidate validation](docs/validation-v0.2.0.md).

- **Cross-environment diagnostics** — Compare Windows and WSL 2, direct connections and proxies (system proxy, environment variables and application settings).
- **Connection testing** — Check DNS, TCP, TLS, HTTP and optional WebSocket handshakes.
- **Process observation** — Observe matching TCP connections from supported applications.
- **Actionable recommendations** — Get practical troubleshooting steps.
- **Shareable reports** — Export privacy-conscious Markdown or JSON reports for GitHub Issues, including two runs of the same service in the v0.2.0 candidate.
- **Offline guides** — Access built-in troubleshooting articles without an internet connection.

## Supported applications

| Application | Network checks | Configuration checks | TCP observation |
| --- | --- | --- | --- |
| Codex | ✅ | ✅ | ✅ |
| Claude Code | ✅ | ✅ | ✅ |
| Git | ✅ | ✅ | ✅ |
| Custom HTTP(S) service | ✅ | Basic | — |

## Getting started

1. Download the Windows executable.
2. Double-click to launch. No installation required.
3. Select the application experiencing connection problems.
4. Confirm the target hostname.
5. Start diagnostics and retry the connection in your application when prompted.
6. Review the results and recommended next steps.

NetTrace runs without administrator privileges.

Windows 11 normally includes the required Microsoft Edge WebView2 runtime.

> [!IMPORTANT]
> The current build is not code-signed, so Windows SmartScreen may warn on first launch. Download only from this repository and verify your download against `SHA256SUMS.txt` on the release page. Do not disable system protection.

> The desktop UI and full single-record reports are primarily in Simplified Chinese. The source build offers an English single-run brief and English two-record Markdown exports.

### Quick interface reference

| Chinese | English |
| --- | --- |
| 网络诊断 | Network diagnostics |
| 预览诊断计划 | Preview this run |
| 目标服务 | Target service |
| 浏览器能打开吗？ | Can your browser connect? |
| 对照 WSL 2 | Compare with WSL 2 |
| 诊断选项 | Diagnostic options |
| 开始诊断 | Start diagnostics |
| 查看示例 | View example |
| 状态 / 耗时 | Status / Timing |
| 诊断记录 | Session history |
| 仅差异 / 双方实测 | Changed facts / Steps measured in both runs |
| 导出报告 | Export report |
| 英文摘要 | English support brief |
| 排查指南 | Troubleshooting guides |

## Example diagnosis

Imagine a local proxy that works on Windows but fails inside WSL 2.

| Check | Windows | WSL 2 |
| --- | --- | --- |
| Direct HTTPS | ✅ Passed | ✅ Passed |
| Proxy TCP connection | ✅ Passed | ❌ Refused |
| Proxy tunnel | ✅ Passed | Not tested |
| HTTPS through proxy | ✅ Passed | Not tested |

**Possible cause**

The proxy is listening on the Windows loopback interface.
Under WSL 2 NAT networking, the same localhost address may refer
to a different environment.

![Simulated timing view with the selected WSL proxy TCP step showing a refusal after 2 ms](docs/images/example.png)

*This screenshot uses simulated diagnostic data. The bars scale to the longest recorded step in this run. A short failed connection is still a failure.*

## FAQ

### Unable to connect to API

This error may occur even when the service's website opens normally.

The website and API may use different domains, proxy settings,
certificate stores or authentication requirements.

Try the following steps.

1. Select the affected application in NetTrace.
2. Enter the exact API hostname shown in the error.
3. Compare direct and proxy connections where permitted.
4. Check DNS resolution, TCP connectivity and TLS verification.
5. Review application-specific proxy and certificate settings.

An HTTP 401 or 403 response means an HTTP service or gateway
responded. Authentication and authorization may still be required.

Never paste API keys into the diagnostic target field.

### Reconnecting 5/5

Codex and other applications may repeatedly reconnect even when
ordinary HTTPS requests succeed.

Possible causes include:

- WebSocket upgrade failures
- Proxy configuration differences
- Incorrect certificate trust settings
- Network timeouts
- Different environment variables inherited by the application

Compare the connection paths in NetTrace.

If you know the documented public WebSocket endpoint, enable
the optional WebSocket handshake test.

A successful HTTPS request alone cannot establish whether a
WebSocket connection will work.

### WSL 里连不上本机代理

**WSL 2 cannot connect to a local Windows proxy.**

This is a common problem when a Windows proxy listens on
`127.0.0.1`, but the application runs inside WSL 2.

Under NAT networking, localhost inside WSL generally refers
to the Linux environment itself.

1. Enable WSL 2 comparison in NetTrace.
2. Select the Linux distribution you actually use.
3. Compare the Windows and WSL proxy connection results.
4. Check the proxy listening address and port.
5. Verify whether WSL uses NAT or mirrored networking.

Avoid exposing your proxy to the entire local network or
disabling your firewall just to troubleshoot connectivity.

### Why does my browser work but my terminal doesn't?

Browsers, terminals and desktop applications may use different
network configurations.

Common differences include:

- System proxy settings
- `HTTP_PROXY`, `HTTPS_PROXY` and `NO_PROXY`
- DNS resolvers
- Certificate trust stores
- Application-specific configuration
- IPv4 and IPv6 connectivity

NetTrace helps you compare these differences.

### Does NetTrace capture my network traffic?

No packet capture is performed.

NetTrace observes matching TCP connection states and runs
independent diagnostic requests. It does not inspect application
traffic contents.

### Does NetTrace automatically fix my network?

No. NetTrace provides diagnostic evidence and recommendations.

It does not automatically modify your proxy settings, firewall,
certificates or application configuration.

## Command line

Download the complete ZIP package from the releases page
to access the CLI.

```powershell
# Run a local self-test
.\cli\nettrace.exe selftest

# Diagnose Codex
.\cli\nettrace.exe check --app codex --browser yes --watch 8

# Compare Claude Code across Windows and WSL
.\cli\nettrace.exe check --app claude --wsl

# Diagnose GitHub connectivity with optional repo scope and launch context
.\cli\nettrace.exe check --app git --target github.com --repo C:\path\to\repo --launch-context terminal

# Export a Markdown report
.\cli\nettrace.exe check --app git --format md --out report.md

# List available options
.\cli\nettrace.exe check --help
```

Standalone Linux CLI packages are also available.

## Privacy

NetTrace is designed to operate locally.

- No account required
- No telemetry
- No report uploads
- No AI service dependency
- No remote troubleshooting server required
- Target hostnames are hidden in exported reports by default
- Diagnostic history is kept in memory during the current session

Network diagnostics necessarily contact the selected service,
applicable proxies and DNS resolvers.

Only test services you are authorized to access.

## How reliable are the results?

NetTrace distinguishes between three types of evidence.

| Evidence | What it represents |
| --- | --- |
| Browser feedback | Information provided by the user |
| Independent probes | Connectivity measured by NetTrace |
| Process observations | Matching TCP connections observed on the operating system |

A successful probe does not prove that the original application
can authenticate or complete its requests.

Likewise, an unobserved connection does not prove that an
application never attempted to connect.

The initial diagnostic engine passed 10 controlled client
reproduction scenarios based on public GitHub Issues.

These results cover the tested scenarios and should not be
interpreted as a real-world accuracy percentage.

[Validation records](docs/validation.md) · [Test cases](docs/gate.md)

## Building from source

Requirements:

- Go 1.26+
- Node.js 24
- npm
- Python 3.10+

```bash
git clone https://github.com/YuanYcc/NetTrace.git
cd NetTrace

go test ./...

python3 scripts/build.py --arch all
```

Build artifacts are written to the `release/` directory.

## Roadmap

- [x] Windows desktop application
- [x] Command-line interface
- [x] WSL 2 comparison
- [x] Codex, Claude Code and Git adapters
- [x] Process-level TCP observation
- [x] Privacy-conscious diagnostic reports
- [x] English README
- [ ] English desktop interface
- [ ] Code signing
- [ ] Additional application adapters
- [ ] More real-world troubleshooting cases
- [ ] Optional community troubleshooting knowledge base

## Contributing

Contributions are welcome.

You can help by submitting reproducible connection problems,
improving diagnostic rules, writing troubleshooting guides,
adding application adapters or contributing translations.

Please remove sensitive information before submitting reports.

[Contributing guide](CONTRIBUTING.md) · [Open an Issue](https://github.com/YuanYcc/NetTrace/issues)

## License

Released under the [MIT License](LICENSE).

NetTrace is an independent open-source project and is not
affiliated with OpenAI, Anthropic or GitHub.

---

<div align="center">

**If NetTrace helped you find a connection problem, consider giving it a star.**

</div>
