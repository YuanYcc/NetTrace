# NetTrace 诊断案例与判定标准

2026-12-22 核对了下列公开 GitHub Issue 的正文和跟帖。这份文档给出复现方案和预期结果，**不代表 NetTrace 已经通过这些测试**。编号固定，方便把测试记录和原始证据对上。

## 如何判断一次诊断是否有用

同一台电脑上，浏览器能打开网页，却不能证明客户端也能通过代理、建立 WebSocket 或完成登录。验证时先记录哪个客户端以何种方式失败，再比较其他路径。

1. **先确定样本和预期。** 在看结果前固定至少 10 个有原因证据的独立 Issue，每个只计一次。记录平台、版本、启动方式、目标、正常条件和故障条件。一个 Issue 的多条跟帖不重复计分。
2. **分开核算两类测试。** 在本地用临时证书、回环服务和独立进程重现网络现象，可以验证诊断逻辑。在相应系统运行原客户端、重现原故障、改变关键条件后恢复，才能验证真实案例。两类结果各有分母。
3. **以第一处可证实的差异为准。** 报告须指出故障发生在哪一侧、哪一步，给出可复核的现象及安全的下一步。仅显示「网络异常」、列出所有可能原因或误判正常对照，都不算命中。无法复现或缺少系统时标为待验证，保留在预选名单。
4. **单独检查误报。** 正常探针、进程名称、已建立的 TCP 连接都不能证明目标应用已经登录。没有观察到连接也可能是采样窗口太短。只凭探针断言真实应用成功或失败，该项不通过。

原定的 **10 例中至少 8 例** 指真实案例。下面的本地对照条件只在隔离环境使用。测试不需要线上账号、真实凭据或修改系统的证书库、代理、防火墙和 hosts 文件。

## 最初六条线索的核实结果

| 原始报告 | 直接证据和限制 |
| --- | --- |
| [Codex #29958](https://github.com/openai/codex/issues/29958) | Windows 上 HTTPS 回退可用，WebSocket 超时。[只给进程设置 HTTPS_PROXY 后重试消失](https://github.com/openai/codex/issues/29958#issuecomment-5460866031)。可检验代理选择差异，见 G14。原帖仍开放。 |
| [Claude Code #98367](https://github.com/anthropics/claude-code/issues/98367) | Windows 企业代理下，扩展可用、终端 CLI 遭拒。独立请求收到 404 说明该请求有响应。[因不活跃关闭](https://github.com/anthropics/claude-code/issues/98367#issuecomment-7455778347)，未获原作者验证的修复。 |
| [Claude Code #84818](https://github.com/anthropics/claude-code/issues/84818) | 主帖对照为桌面内置 CLI 与 npm CLI。[浏览器正常、终端安全软件补丁生效](https://github.com/anthropics/claude-code/issues/84818#issuecomment-5539175395)来自另一人的不同部署。原帖[因不活跃关闭](https://github.com/anthropics/claude-code/issues/84818#issuecomment-6808303881)。 |
| [Claude Code #85619](https://github.com/anthropics/claude-code/issues/85619) | 同一可执行文件直接启动可用，扩展启动遇到重置或拒绝。[更改 IPv6 和 VPN 适配器均无效](https://github.com/anthropics/claude-code/issues/85619#issuecomment-5245724668)，随后[因不活跃关闭](https://github.com/anthropics/claude-code/issues/85619#issuecomment-5616972058)。无法归因于 IPv6。 |
| [Codex #6620](https://github.com/openai/codex/issues/6620) | WSL 中同一密钥经 curl 成功，CLI 的账号登录方式也能用。Windows 与 WSL、客户端、认证方式均可影响结果。[VPN 相关跟帖](https://github.com/openai/codex/issues/6620#issuecomment-4400653041)描述另一组条件。原帖仍开放。 |
| [Cline #8417](https://github.com/cline/cline/issues/8417) | [关闭说明](https://github.com/cline/cline/issues/8417#issuecomment-3733810944)引用了 [#5431](https://github.com/cline/cline/issues/5431)。后者两人分别在[关闭](https://github.com/cline/cline/issues/5431#issuecomment-3173085865)和[开启](https://github.com/cline/cline/issues/5431#issuecomment-3173237600)代理支持后恢复。应比较配置，不能统一推荐一个开关值。 |

## 可重放的故障条件

**A** 表示原报告的正常与故障对照、原作者的修复反馈或项目方的复现能支持文中列出的原因。**B** 表示只确认了故障层，或修复证据来自相似案例。B 可用于检验提示是否准确，不能作为原应用内部原因已确认的依据。补充链接用于交叉核实，不增加得分。

以下 15 组中有 12 组为 A，3 组为 B。证据等级仅描述公开记录的充分程度。

| 按症状查找 | A 组 | B 组 |
| --- | --- | --- |
| 解析、地址选择或回环连接异常 | G01、G09、G12 | — |
| 不同进程的代理配置或路径不一致 | G02、G03、G14 | G04 |
| TLS 证书或应用信任设置异常 | G05、G06、G10、G13、G15 | — |
| 收到 HTTP 响应，但服务拒绝或升级失败 | G07 | G08、G11 |

### G01 · WSL 解析超时 · A

[microsoft/WSL #10520](https://github.com/microsoft/WSL/issues/10520) 中，VPN 接入后，WSL 经 DNS 隧道解析超时，直接问可用的解析器却能成功。[排查记录](https://github.com/microsoft/WSL/issues/10520#issuecomment-1740124046)指向 Windows 名称解析策略。[原作者确认](https://github.com/microsoft/WSL/issues/10520#issuecomment-1740164033)策略指定的 DNS 服务器路由受到影响，两种针对性调整均恢复了解析。

- 对照时给同一测试域名设置两个隔离的解析环境，一个返回回环地址，另一个超时。
- 应定位到失败侧的名称解析。没有目标地址时，TCP 和 TLS 应标为未验证。若代理代为解析，还需独立记录代理路径。
- 仅凭 DNS 超时无法断定存在特定 VPN、策略或路由冲突。

### G02 · 旧进程继承了已失效的代理 · A

[microsoft/WSL #41505](https://github.com/microsoft/WSL/issues/41505) 展示了 Windows 代理退出后，旧的 WSL 进程树仍将代理变量传给新终端，导致连接被拒。[项目方说明](https://github.com/microsoft/WSL/issues/41505#issuecomment-5688304096)解释了已有进程保留启动时环境的行为。

- 让两个子进程访问同一个可用的本地服务。一个继承指向已关闭回环端口的代理变量，另一个使用当前可用路径。
- 应指出故障发生在连接代理时，并建议比较启动环境。仅有新进程的环境快照时，不能确定旧进程保存了什么。
- 与 G12 的区别在于此例的旧代理已经停止，重新创建进程树后配置发生变化。

### G03 · Git 的代理例外未生效 · A

[git-for-windows/git #4171](https://github.com/git-for-windows/git/issues/4171) 中，Git 2.39.0.windows.1 没有按域名后缀应用 `no_proxy`，代理在 CONNECT 阶段返回 504。[升级 libcurl 的修复](https://github.com/git-for-windows/git/issues/4171#issuecomment-1361106010)得到[原作者验证](https://github.com/git-for-windows/git/issues/4171#issuecomment-1361689517)，并已[随版本发布](https://github.com/git-for-windows/git/issues/4171#issuecomment-1362555803)。

- 让测试域名命中例外列表，在本地对比遵守例外时的直连与忽略例外时返回 504 的代理。使用独立的测试配置。
- 应指出两条路径不同，504 来自代理隧道建立阶段。若没有实际路由证据，只能提示核对例外匹配和 Git 版本。
- 单纯构造一个 504 不能证明安装的 Git 存在历史回归。

### G04 · 代理要求认证 · B

[anthropics/claude-code #70410](https://github.com/anthropics/claude-code/issues/70410) 报告启用沙箱后 HTTP 钩子收到 407，[原作者确认 2.1.191 恢复](https://github.com/anthropics/claude-code/issues/70410#issuecomment-4993304230)，具体实现缺陷未披露。另见 [dotnet/runtime #66133](https://github.com/dotnet/runtime/issues/66133) 的 Windows 11 无代理凭据复现和[维护者对隧道错误的解释](https://github.com/dotnet/runtime/issues/66133#issuecomment-1057951118)。

- 本地代理收到 CONNECT 后直接返回 407，正常对照允许连接。无需构造任何真实账号或认证报文。
- 应报告代理要求认证，并保留 407。此时目标 TLS 和 HTTP 尚未验证，不能提示更换服务端 API 密钥。
- 只能确认代理挑战，无法区分未带凭据、凭据不匹配或认证方式不兼容。

### G05 · 信任库不接受所见证书链 · A

[git-for-windows/git #4084](https://github.com/git-for-windows/git/issues/4084) 实际失败的是 Git Bash 中的 curl，它能连上服务，却无法找到受信任的签发者。[原作者](https://github.com/git-for-windows/git/issues/4084#issuecomment-1322084775)和[另一位用户](https://github.com/git-for-windows/git/issues/4084#issuecomment-1322359306)均将问题隔离到安全软件的 HTTPS 扫描环节。

- 本地 HTTPS 服务使用临时 CA 签发的有效证书。只让一个测试客户端的独立信任库包含该 CA。
- 应定位到 TLS 信任链验证，并提示核对应用与系统的信任来源。测试期间始终启用证书验证。
- 未知签发者也可能来自服务端漏发中间证书，不能凭此断定安全软件介入或建议关闭防护。

### G06 · 证书链中存在过期证书 · A

[anthropics/claude-code #112364](https://github.com/anthropics/claude-code/issues/112364) 中，Windows 信任库内新旧签发证书并存，旧版本 CLI 报过期，浏览器可用。跟帖用[同名同密钥的新旧中间证书复现](https://github.com/anthropics/claude-code/issues/112364#issuecomment-7191658478)，[项目方确认 2.1.257 已修复](https://github.com/anthropics/claude-code/issues/112364#issuecomment-7260286311)。

- 用临时测试信任库比较有效中间证书与过期中间证书。重现原缺陷还要求旧版客户端在两份证书并存时选错链。
- 应缩小到证书有效期或证书链选择，并建议核对系统时钟。无法获知具体过期证书时，不应断言网站证书过期。
- 只有过期叶证书的测试只能验证过期提示，不覆盖原问题的选链逻辑。

### G07 · WebSocket 升级被重定向 · A

[websockets/ws #893](https://github.com/websockets/ws/issues/893) 中，直接连接正常，经 Apache 反向代理建立 WSS 时收到 302。原作者[确认修复有效](https://github.com/websockets/ws/issues/893#issuecomment-260734878)并[说明路径末尾多了斜杠](https://github.com/websockets/ws/issues/893#issuecomment-619504434)。

- 让本地 HTTPS 服务响应普通请求，并在指定的错误升级路径返回 302。正确路径完成有效的 WebSocket 握手。
- 应区分普通 HTTPS 可达与升级被重定向，提示核对路径和代理转发规则。不得自动跟随到新主机。
- 未提供已知的 WebSocket 路径时，应标为未验证。不能因为根路径不支持升级就断言客户端的 WSS 失败。

### G08 · 升级请求收到普通网页 · B

[websockets/ws #1093](https://github.com/websockets/ws/issues/1093) 中服务器对升级请求返回 200。[维护者指出响应是普通 HTTP](https://github.com/websockets/ws/issues/1093#issuecomment-298396555)，[另一位用户确认补全 Nginx 升级头转发后恢复](https://github.com/websockets/ws/issues/1093#issuecomment-1663308420)。原作者更换库后未查明原因。另见 [socketio/socket.io #3508](https://github.com/socketio/socket.io/issues/3508) 的路径匹配对照。

- 让一条本地路径对升级请求按普通 HTTP 返回 200，另一条路径返回 101 及匹配的升级头和 `Sec-WebSocket-Accept`。
- 应识别未完成升级，并提示检查路径和反向代理。HTTP 200 只说明收到普通响应。
- 负对照还应包含状态码为 101 但握手校验值错误的响应，防止仅看状态码就判为成功。

### G09 · 同一主机的 IPv4 可用、IPv6 被拒 · A

[node-fetch/node-fetch #1624](https://github.com/node-fetch/node-fetch/issues/1624) 中，Windows 上 Node 18 访问 localhost 时连接 `::1` 被拒，[同一服务经 IPv4 返回 200](https://github.com/node-fetch/node-fetch/issues/1624#issuecomment-1212802785)。[项目方确认已找到原因](https://github.com/node-fetch/node-fetch/issues/1624#issuecomment-1408260062)，[调整地址选择顺序的对照](https://github.com/node-fetch/node-fetch/issues/1624#issuecomment-2064109796)也得到验证。

- 本地仅在 IPv4 回环地址监听，让同一名称同时解析到 IPv4 和 IPv6 回环地址，分别对同一端口发起连接。
- 应指出两种地址的可达性不同。自动回退成功时，也应保留单独失败的那条路径作为线索。
- 如果测试机没有 IPv6 回环或没有双栈解析，应标为条件不满足。未观测到原应用的地址选择时，不应归因于它偏好 IPv6。

### G10 · 连接到了证书名称不匹配的服务 · A

[docker/for-win #7938](https://github.com/docker/for-win/issues/7938) 中，请求仓库服务时收到其他域名的证书。[原作者确认移除过时的 hosts 映射后恢复](https://github.com/docker/for-win/issues/7938#issuecomment-668918299)。

- 在隔离的解析器中，分别把同一测试名称映射到证书名称正确和错误的本地 TLS 服务。两张证书均由测试客户端信任的临时 CA 签发。
- 应定位到主机名与证书不符，提示核对域名、地址解析和代理。与 G05 的未知签发者分开报告。
- 没有看到具体映射时，不能断言用户修改过 hosts 文件。

### G11 · HTTP 层拒绝请求 · B

[openai/codex #54327](https://github.com/openai/codex/issues/54327) 中，浏览器策略初始化收到 403 拒绝页，[原作者确认更新后恢复](https://github.com/openai/codex/issues/54327#issuecomment-6199578306)。拒绝规则没有公开。可对照 [cli/cli #9514](https://github.com/cli/cli/issues/9514) 中[权限差异引起 403 的说明](https://github.com/cli/cli/issues/9514#issuecomment-2313486792)与[原作者的恢复记录](https://github.com/cli/cli/issues/9514#issuecomment-2311517523)。

- 让同一本地服务在 TLS 成功后分别返回 200 和 403，代理 CONNECT 阶段不返回错误。
- 应明确请求收到了 HTTP 拒绝响应，连接层已可达。保留 401、403、405 等原始状态码。若使用 HEAD 探测，405 可能仅表示该端点不支持这一请求方法。
- 无凭据探针的拒绝响应不能证明真实登录请求被拒，也不能断言账号、IP、VPN 或地区受限。

### G12 · Windows 的本机服务无法从 WSL 回环访问 · A

[microsoft/WSL #5211](https://github.com/microsoft/WSL/issues/5211) 报告 Windows 的代理正在本机监听，WSL 2 连接同一回环端口被拒。[项目方解释了镜像与 NAT 的差异](https://github.com/microsoft/WSL/issues/4619#issuecomment-4480010104)，另有[镜像模式的对照步骤](https://github.com/microsoft/WSL/issues/5211#issuecomment-1783883702)和[Windows 11 恢复反馈](https://github.com/microsoft/WSL/issues/5211#issuecomment-1813740861)。

- 让服务仅在宿主的回环地址监听。在宿主和隔离网络环境访问相同回环地址及端口，保持代理配置不变。
- 应指出宿主能建立 TCP 连接、另一环境连接被拒，建议核对回环归属和网络模式。
- 两个独立端口的测试仅覆盖连接拒绝。未运行 WSL 2 时，不能声称验证过 WSL 的 NAT 或镜像行为。

### G13 · Git 指定的 CA 文件不存在 · A

[git-for-windows/git #2718](https://github.com/git-for-windows/git/issues/2718) 中，配置的 `http.sslCAInfo` 路径拼写错误。[指出路径问题](https://github.com/git-for-windows/git/issues/2718#issuecomment-649535104)后，[原作者确认修正即恢复](https://github.com/git-for-windows/git/issues/2718#issuecomment-650108065)。

- 在临时 Git 配置中比较有效的测试 CA 文件与不存在的路径，避免改动用户全局配置。记录使用的 TLS 后端。
- 应提示指定的 CA 文件无法使用，并指出配置来源。分享报告无需包含本机完整路径。
- 某些 TLS 后端可能忽略该设置。只读取到无效路径时应提示配置风险，保留是否实际生效的疑问。

### G14 · Codex 的系统代理与进程代理选择不同 · A

[openai/codex #29958](https://github.com/openai/codex/issues/29958) 中，HTTPS 回退可用，WebSocket 超时。[只改变进程代理变量的前后对照](https://github.com/openai/codex/issues/29958#issuecomment-5460866031)提示代理选择有关。[另一个已关闭的案例 #49626](https://github.com/openai/codex/issues/49626)记录 CLI 从握手超时恢复到 HTTP 101，并有[桌面端使用系统代理后恢复的独立反馈](https://github.com/openai/codex/issues/49626#issuecomment-6096208149)。

- 构造两条本地路径，普通 HTTPS 均可达，指定的 WebSocket 端点仅在一条路径上完成有效握手。比较系统代理设置和子进程继承的代理变量。
- 应提示代理选择与 WebSocket 结果一起变化。系统代理和环境变量不同本身不足以判为故障。
- 具体实现缺陷仍待确认。独立进程的 HTTPS 401 或 WebSocket 101 都不能证明桌面端已恢复。

### G15 · 子程序未获得它需要的 CA 设置 · A

[openai/codex #32648](https://github.com/openai/codex/issues/32648) 中，Codex 已设置通用证书变量，Cargo 仍然无法验证代理证书。仅补充 `CARGO_HTTP_CAINFO` 即成功，[原作者核实后续版本已传入该变量](https://github.com/openai/codex/issues/32648#issuecomment-5627967803)。

- 两个测试进程访问同一个使用临时 CA 的本地 HTTPS 服务。一个读取通用信任设置，另一个仅使用自身专用配置。补齐专用设置后重试。
- 应指出客户端读取的信任来源不同。只有确认子进程实际使用的配置后，才能进一步定位到变量传递。
- 原例为 macOS 下 Codex 启动 Cargo。替代进程可以检验配置差异，不能代替对实际 Cargo 或 Windows 的验证。

## 记录一次复现

每次运行单独记录下面的字段。由复现者保留未公开的原始证据，分享前移除凭据、私有域名、用户目录和完整命令行。

| 字段 | 应记录的内容 |
| --- | --- |
| 样本和条件 | G 编号、Issue 链接、平台和版本、客户端版本、启动方式、唯一改变的条件 |
| 观测来源 | 应用自身日志或行为、进程连接观测、独立探针、仅配置读取分别列出 |
| 正常对照 | 是否可用，实际完成到哪一步 |
| 故障与恢复 | 第一处差异、恢复时只改了什么、能否再次重现 |
| 诊断评价 | 报告指出的故障范围、证据、错误归因、未验证项 |
| 结果归类 | 本地机制测试或真实案例验证，记录命中、未命中或待验证及理由 |
