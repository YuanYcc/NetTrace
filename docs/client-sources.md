# 在 Linux 回环环境复现客户端差异

这些公开记录可用来设计原客户端对照测试。与[完整案例集](cases.md)相比，这里优先选取能用当前客户端、临时配置和本地服务触发的条件。2026-12-22 核对了原帖和相关跟帖。表中列的是**预期观察**，实际通过情况以运行记录为准。

测试时仅使用回环服务、临时 CA 和隔离子进程。只改变表中指出的一项，让客户端先失败再恢复。普通 HTTP、HTTPS、代理 CONNECT 和 WebSocket 升级的结果分别记录。验证 TLS 时保留证书校验。剔除个人配置和凭据，代理只对测试回环目标生效。

## 代理与应用配置

| 客户端及证据 | 只改哪一项 | 预期观察与限制 |
| --- | --- | --- |
| [Git #2718](https://github.com/git-for-windows/git/issues/2718) · [路径错误](https://github.com/git-for-windows/git/issues/2718#issuecomment-649535104) · [修正后恢复](https://github.com/git-for-windows/git/issues/2718#issuecomment-650108065) | 对同一本地 HTTPS Git 仓库运行 `git ls-remote`，只把 `http.sslCAInfo` 从拼错的文件路径改为正确的测试 CA 路径。 | 先提示无法加载 CA 文件，后能完成查询。原报告使用 Windows，实际记录要注明本机 Git 的 TLS 后端。 |
| [curl #2324](https://github.com/curl/curl/issues/2324) · [使用者对照](https://github.com/curl/curl/issues/2324#issuecomment-402763698) · [原因解释](https://github.com/curl/curl/issues/2324#issuecomment-416450391) | 同一明文 HTTP 代理支持 CONNECT。只把代理 URL 的 `https://` 改为 `http://`，目标始终使用 HTTPS。 | 错误时到代理的 TLS 失败，修正后建立隧道并完成目标 TLS。这里取原帖跟进者的明确对照。另有 [Requests #5843](https://github.com/psf/requests/issues/5843) 的同类报告。 |
| [curl #6941](https://github.com/curl/curl/issues/6941) · [维护者定位](https://github.com/curl/curl/issues/6941#issuecomment-825683502) | 同一本地 HTTPS 目标，先经不接受 CONNECT 的测试代理访问，再直接访问。 | 代理在 CONNECT 阶段返回 405，直接请求成功。报告须区分代理拒绝与目标站点拒绝 HTTP 方法。 |
| [Node.js #20432](https://github.com/nodejs/node/issues/20432) · [加载时机说明](https://github.com/nodejs/node/issues/20432#issuecomment-385493475) | 用同一绝对路径，先在 Node 代码开始时设置 `NODE_EXTRA_CA_CERTS`，再在启动 Node 之前设置。 | 前者未信任临时 CA，后者通过。即使进程内能看到相同的变量值，启动时读取的信任配置也可能不同。 |
| [Requests #6108](https://github.com/psf/requests/issues/6108) · [维护者解释](https://github.com/psf/requests/issues/6108#issuecomment-1100901033) | 子进程已有 `REQUESTS_CA_BUNDLE`。对同一预处理请求，先调用 `Session.send`，再把 `merge_environment_settings` 的结果传给它。 | 仅第二次采用指定的 CA。若省略原帖使用的代理，只能验证预处理请求合并 CA 设置的行为。 |

## 地址、证书与 WebSocket

| 客户端及证据 | 只改哪一项 | 预期观察与限制 |
| --- | --- | --- |
| [Node.js #43908](https://github.com/nodejs/node/issues/43908) · [原作者确认地址族差异](https://github.com/nodejs/node/issues/43908#issuecomment-1189939615) | 服务只监听 IPv4 回环地址。使用双栈的 localhost，固定端口，在 `net.connect` 中把 `family` 从 6 改为 4。 | 一侧连接被拒，另一侧可连。显式选择地址族可避免新版自动回退掩盖问题。不能据此声称新版默认选择了错误的地址。 |
| [Requests #3403](https://github.com/psf/requests/issues/3403) · [维护者解释](https://github.com/psf/requests/issues/3403#issuecomment-232792905) | 临时 CA 已受信任，证书仅含 `DNS:localhost`。固定 HTTP Host 头，只把 URL 的主机由 `127.0.0.1` 改为 `localhost`。 | IP 地址验证失败，名称验证通过。HTTP Host 头在 TLS 握手之后发送，无法改变证书校验名称。 |
| [Node.js #16336](https://github.com/nodejs/node/issues/16336) · [中间证书说明](https://github.com/nodejs/node/issues/16336#issuecomment-338202606) · [浏览器补链观察](https://github.com/nodejs/node/issues/16336#issuecomment-338431616) | Node HTTPS 客户端固定信任测试根 CA。让本地服务从只发叶证书改为同时发送签发它的中间证书。 | 未补全时证书链无法验证，补全后通过。实际测试无需下载证书，也无法由此断言浏览器一定会补链。 |
| [Gorilla WebSocket #449](https://github.com/gorilla/websocket/issues/449) · [原作者定位](https://github.com/gorilla/websocket/issues/449#issuecomment-437299986) · [项目方说明](https://github.com/gorilla/websocket/issues/449#issuecomment-437372665) | 测试 WebSocket 服务要求同源 Origin。相同的 Go Dialer 先省略此头，再附加与本地服务一致的 Origin。 | 第一次升级遭 403 拒绝，第二次握手有效。仅从 403 可知升级请求被拒，无法识别具体规则。 |
| [Node ws #2105](https://github.com/websockets/ws/issues/2105) · [原作者定位](https://github.com/websockets/ws/issues/2105#issuecomment-1352342739) · [项目方说明](https://github.com/websockets/ws/issues/2105#issuecomment-1352936986) | WSS 客户端、测试 CA、端口和路径不变。先用仅提供明文 HTTP 的 `WebSocketServer({port, host: '127.0.0.1'})`，再挂在真正的 HTTPS 服务器上。两者均仅监听回环。 | 明文端口无法完成 TLS，HTTPS 端口完成 WebSocket 升级。前者尚未进行 WebSocket 握手。 |

## 可替换条件及其局限

- [HTTPX #2709](https://github.com/encode/httpx/issues/2709) 的报告人使用 `AsyncClient(trust_env=False)` 后恢复。给隔离的子进程传入指向已停止的本地代理的环境变量，比较读取环境与不读取环境的行为。该测试只检查是否采用代理，不能证明 Docker 的 `NO_PROXY` 存在错误。
- [Node ws #1846](https://github.com/websockets/ws/issues/1846) 的[原作者确认端口位置写错](https://github.com/websockets/ws/issues/1846#issuecomment-775551379)。可按[项目方示例](https://github.com/websockets/ws/issues/1846#issuecomment-775343777)建立只接收指定路径的服务，比较路径错误与路径正确的握手。原帖没有留下完整的错误 URL，只做路径错误时应标为同类故障测试。

复现报告须写明运行的实际客户端、版本和平台。若只模拟了相同的 HTTP 状态码，或把原客户端换成独立探针，请单列为机制测试。一次连接成功只能证明这一次、这条路径完成了相应步骤。
