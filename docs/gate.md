# 验证计划

冻结于 2026-12-22，运行前选定以下 10 个不同 Issue。首批选择的是能在隔离的本地网络中打开真实客户端、独立改变一个条件的案例。所有目标、代理、证书和仓库都由测试临时创建，不访问原帖中的网站，不使用个人凭据。原始证据见 [客户端来源](client-sources.md)，更广的 Windows 和 WSL 线索见 [跨环境案例](cases.md)。

## 原客户端的本地复现

同一行必须同时具备以下证据才能算命中。

1. 对应客户端或库在故障条件下真实失败，并返回期望类型的错误。
2. 对照改变关键条件后，客户端成功访问同一项本地服务。
3. 独立运行 NetTrace 的实际探针、配置检查和判定逻辑。报告的主要线索指向表中指定的步骤，正确区分失败侧和正常侧。正常对照不能出现相同错误。
4. 诊断不能声称已经知道原应用的内部状态。遇到缺失依赖或无法复现时保留在分母，不补位。

| 编号 | 客户端与 Issue | 控制条件 | 预期缩小的范围 |
| --- | --- | --- | --- |
| C01 | [Git #2718](https://github.com/git-for-windows/git/issues/2718) | Git 实际使用的 CA 文件路径存在与否 | Git 的 http.sslCAInfo 指向不可用文件 |
| C02 | [Node.js #43908](https://github.com/nodejs/node/issues/43908) | 同一个 localhost 仅监听 IPv4，客户端分别选 IPv6 和 IPv4 | IPv6 TCP 拒绝，IPv4 成功 |
| C03 | [Requests #3403](https://github.com/psf/requests/issues/3403) | 同一站点的 URL 使用 IP 或证书里的名称 | TLS 主机名校验 |
| C04 | [curl #2324](https://github.com/curl/curl/issues/2324) | 将同一明文代理标记为 HTTPS 或 HTTP | 在代理自身的 TLS 阶段失败 |
| C05 | [Node.js #20432](https://github.com/nodejs/node/issues/20432) | 启动后与启动前配置额外 CA | TLS 信任来源，不能推断实际变量读取时机 |
| C06 | [Requests #6108](https://github.com/psf/requests/issues/6108) | 预构建请求是否合并环境设置 | TLS 信任来源，不能推断具体调用方式 |
| C07 | [HTTPX #2709](https://github.com/encode/httpx/issues/2709) | 是否读取失效的本机代理 | 代理端口拒绝、直连可用 |
| C08 | [Gorilla WebSocket #449](https://github.com/gorilla/websocket/issues/449) | 升级请求是否包含所需同源 Origin | 普通请求有响应，握手被拒，不能推断服务端规则 |
| C09 | [curl #6941](https://github.com/curl/curl/issues/6941) | 直接连接或使用禁止 CONNECT 的代理 | CONNECT 405，与目标服务 HTTP 405 分开 |
| C10 | [Node.js #16336](https://github.com/nodejs/node/issues/16336) | 是否发送必要的中间 CA | TLS 信任链不完整，不能判定缺哪张证书 |

通过条件是 10 例中至少 8 例缩小到目标层。连续多次运行不增加样本数。三个不同 Issue 都涉及 TLS 信任链，分数不能当作泛化准确率。

## 实机与机制测试另计

这些实验会用真实客户端复现故障机制，不会重建原帖整台电脑、完整软件版本和网络拓扑。原平台的 Windows 11、WSL 2、Codex 与 Claude Code 组合仍需独立验收。两者不能互相代替。补充的 G 组使用专用测试服务、临时解析器及环境快照验证边界，不能并入 C 组分子。
