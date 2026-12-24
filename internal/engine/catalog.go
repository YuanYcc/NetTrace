package engine

// Static copy also serves as an allowlist. Never echo peer messages or local file paths.
type advice struct {
	title, detail, guide string
	steps                []string
}

func note(title, detail, guide string, steps ...string) advice {
	return advice{title, detail, guide, steps}
}

var catalog = map[string]advice{
	"wsl_proxy_loopback": note("WSL 连不上本机代理", "Windows 同类回环代理路径有 HTTP 响应，WSL 的回环代理连接失败。两边的 localhost 可能指向不同的系统；未确认代理地址和端口完全相同。", "wsl",
		"在 Windows 确认代理软件还在运行，核对它显示的监听端口。",
		"在 WSL 核对代理地址和网络模式。如果使用 NAT，先向管理员确认可访问的宿主地址。",
		"从同一终端重新打开应用再试。不要为了排查把代理开放给整个局域网。"),
	"wsl_failed": note("两边的连接结果不同", "本机有 HTTP 响应，WSL 内的所有已测路径都没有收到响应。", "wsl",
		"展开对照表，查看 WSL 最早失败的一步。", "在同一发行版中核对 DNS、代理和证书配置后重试。"),
	"wsl_unavailable": note("未能完成 WSL 对照", "本机结果仍可查看。此轮没有可用的 WSL 探针结果。", "wsl",
		"确认已安装并能打开所选 WSL 2 发行版。", "检查发行版是否允许在临时目录运行程序，或直接在其中使用 Linux 版 CLI。"),
	"wsl_bundle_missing":     note("安装包缺少 WSL 探针", "本机结果仍可查看。没有执行 WSL 诊断。", "wsl", "重新获取完整发行包，或者直接在 WSL 中运行 Linux 版 CLI。"),
	"wsl_distro_unavailable": note("找不到可用的所选 WSL 2 发行版", "发行版可能已被移除、未安装或暂时无法枚举。没有取得 WSL 样本。", "wsl", "在 Windows 运行 wsl -l -v 检查发行版状态，并重新选择。"),
	"wsl_launch_failed":      note("WSL 探针未能启动或正常退出", "没有取得 WSL 样本；这不表示目标网络不可达。", "wsl", "手动打开所选 WSL 2 发行版，确认临时目录允许执行程序，或者使用 Linux 版 CLI。"),
	"wsl_timeout":            note("等待 WSL 探针超时", "诊断可能尚未运行完毕，本机结果仍可查看。", "wsl", "先确认发行版能够启动，再适度延长超时重试。"),
	"wsl_response_invalid":   note("WSL 探针返回无效结果", "未接受不符合报告协议的数据，无法判断 WSL 网络状态。", "wsl", "确认使用完整且版本匹配的发行包，再重试。"),
	"target_dns_failed":      note("SOCKS5 本地目标解析失败", "这条路径采用本地 DNS 解析目标；没有通过代理连接目标。代理地址的 DNS 和 TCP 另有记录。", "dns", "检查本地 DNS 与应用实际使用的代理解析方式。SOCKS5H 会将域名交给代理。"),
	"target_dns_timeout":     note("SOCKS5 本地目标解析超时", "本地 DNS 未能及时解析目标。未改用 SOCKS5H 或发出目标连接。", "dns", "核对本地 DNS 和代理配置，稍后重试。"),
	"no_proxy": note("没有可用的代理路径", "本轮选择了仅代理，但没有找到适用于目标的手动代理。未尝试直连。", "proxy",
		"检查系统代理、应用代理和 NO_PROXY。自动配置脚本不会执行。", "如果网络政策允许，可改为对照直连后重试。"),
	"dns_failed":        note("没能找到服务器地址", "域名解析没有得到可用地址，尚未建立连接。", "dns", "确认目标域名拼写正确，企业内网站点可能需要先连接 VPN。", "比较本机和 WSL 的 DNS 设置，确认它们能使用同一网络。"),
	"dns_timeout":       note("查询服务器地址超时", "域名解析未在设定时间内返回，后续连接未验证。", "dns", "先确认 VPN 或公司网络连接正常，再重试。", "如果只有 WSL 超时，核对 DNS 隧道和系统名称解析策略。"),
	"tcp_refused":       note("目标端口拒绝连接", "地址可用，但建立 TCP 连接时收到拒绝。", "tcp", "检查网站协议、端口以及服务有没有启动。", "如果目标是 localhost，请确认应用和服务是否处在同一个系统。"),
	"tcp_timeout":       note("连接服务器超时", "在限定时间内没有连上目标端口。", "tcp", "检查网络、VPN 和目标端口，核对应用是否需要代理。", "稍后再试或在设置中延长超时，保留结果交给网络管理员。"),
	"tcp_failed":        note("没能连上目标端口", "TCP 连接未建立，证书和应用登录都还没有验证。", "tcp", "核对服务地址、端口和当前网络。", "比较直连和代理的结果，查看是否只有一种路径受影响。"),
	"ipv6_failed":       note("IPv4 能连上，IPv6 没有连上", "同一名称的两类地址表现不同。仅使用 IPv6 的客户端可能失败。", "dns", "确认服务是否同时监听 IPv4 和 IPv6，特别是 localhost。", "核对客户端的地址选择和回退行为，无需关闭系统 IPv6。"),
	"ipv4_failed":       note("IPv6 能连上，IPv4 没有连上", "同一名称的两类地址表现不同。仅使用 IPv4 的客户端可能失败。", "dns", "检查目标的 IPv4 记录和路由。", "确认客户端是否支持 IPv6 或自动切换地址。"),
	"proxy_config":      note("无法识别代理设置", "代理地址格式或协议不受支持，这条路径没有发出请求。", "proxy", "按代理软件给出的协议和端口核对地址。支持 HTTP、HTTPS、SOCKS5 和 SOCKS5H。"),
	"proxy_dns":         note("没能解析代理地址", "尚未连接代理，目标站点的 DNS 也未通过这条路径验证。", "proxy", "核对代理服务器名称、内网连接及 DNS。"),
	"proxy_refused":     note("代理端口拒绝连接", "连接在到达代理时被拒绝，还没开始连接目标网站。", "proxy", "打开代理软件，核对地址、端口和协议。", "如果刚换过代理，请彻底退出并重新打开终端和应用，避免继承旧设置。"),
	"proxy_timeout":     note("连接代理超时", "代理端口没有及时响应。目标服务是否可用仍待确认。", "proxy", "核对代理地址和端口，检查是否需要接入指定网络。", "如果只在 WSL 超时，先看代理是否监听在 Windows 的回环地址。"),
	"proxy_failed":      note("没能连接代理", "请求在访问目标服务之前中断。", "proxy", "检查代理进程、地址和所需网络。", "比较应用自身、系统和启动终端的代理设置。"),
	"proxy_tls":         note("与代理的加密连接失败", "失败的是代理自身的 TLS 握手，尚未验证目标网站证书。", "proxy", "核对代理入口协议。访问 HTTPS 网站也可能使用 HTTP 代理。", "确认代理证书来自可信管理员并且在有效期内。"),
	"proxy_auth":        note("代理要求身份验证", "代理返回 407。NetTrace 的独立请求不会发送账号、密码或登录凭据。", "proxy", "检查客户端是否支持公司代理要求的登录方式。", "向管理员确认正确的认证方式。无需更换应用的 API 密钥。"),
	"proxy_denied":      note("代理拒绝建立通道", "代理在建立 CONNECT 隧道时返回 403，还没有收到目标网站的响应。", "proxy", "确认代理允许访问这个域名和端口。", "将脱敏报告交给网络管理员核对策略。"),
	"proxy_upstream":    note("代理没能接通目标服务", "代理在 CONNECT 阶段返回网关错误，目标的 TLS 和 HTTP 尚未验证。", "proxy", "核对代理的上游连接和目标域名。", "如果本应直连，检查 NO_PROXY 的后缀匹配和 Git 版本。"),
	"proxy_tunnel":      note("代理通道未建立", "已经连上代理，但未能建立到目标的隧道。", "proxy", "确认使用的代理协议与端口一致。", "检查代理是否需要认证或限制目标端口。"),
	"proxy_bypass_diff": note("例外规则可能影响连接", "目标匹配代理例外。直连有响应，强制走代理时失败。不同应用对例外规则的解释可能不同。", "proxy", "在应用启动环境核对 NO_PROXY、代理例外及域名后缀。", "如果是 Git，检查 Git 和 libcurl 版本，再看应用是否实际连到代理。"),
	"system_env_diff":   note("系统与终端代理设置不同", "Windows 手动代理和 NetTrace 继承的代理不同。仅凭设置差异不能断定应用选了哪条路径。", "proxy", "从启动应用的同一个入口核对设置，比较代理和直连的结果。", "更改设置后，重启原来的 IDE 或终端再试。"),
	"env_conflict":      note("大小写代理变量不一致", "环境里存在不同的大小写代理值。探针采用小写优先，应用的选择可能不同。", "proxy", "请在应用启动环境中核对大写和小写代理变量。"),
	"cert_missing":      note("指定的证书文件不可用", "配置中的 CA 文件不存在、为空或无法访问。是否影响该应用取决于它使用的证书库。", "tls", "在原启动环境核对下方列出的配置项和证书文件路径。", "从管理员获取正确的 CA 文件，修正后重启应用。请保留证书验证。"),
	"git_insecure":      note("发现 Git 证书验证风险", "Git 配置中存在关闭 TLS 校验的设置。探针始终验证证书。", "tls", "请先确认可信 CA 的来源，再恢复证书校验并重试。"),
	"tls_time":          note("证书链的有效期有问题", "证书链中的某一张证书已过期或还未生效。系统时间也会影响结果。", "tls", "检查系统日期、时区和时间同步。", "时间正确时，请管理员检查网站及中间证书的有效期和客户端版本。"),
	"tls_hostname":      note("证书与目标域名不匹配", "收到的证书不能证明所填主机名的身份。", "tls", "核对目标域名，不要把域名替换为 IP 测试证书。", "检查 hosts、DNS 和代理是否把请求转到了其他服务。"),
	"tls_untrusted":     note("无法验证证书的签发者", "探针的信任库无法建立可信证书链。浏览器和应用可能使用不同的 CA。", "tls", "确认公司代理或网站是否缺少受信任的根证书或中间证书。", "核对应用自己的 CA 配置，并在启动前设置。只使用可信来源的证书。"),
	"tls_failed":        note("加密握手未完成", "TCP 已连接，但没有建立受验证的 TLS 会话。", "tls", "核对 HTTPS 协议和端口。", "检查代理是否支持 TLS 1.2 或更新版本，以及当前网络是否需要客户端证书。"),
	"http_failed":       note("没有收到有效的 HTTP 响应", "已建立底层连接，但站点没有返回可识别的 HTTP 响应。", "tcp", "检查服务类型、协议和端口是否正确。", "确认目标是否允许匿名 HEAD 请求，再从应用内重试。"),
	"http_redirect":     note("收到重定向，未跟随跳转", "匿名请求收到了 HTTP 3xx 响应。为避免访问未选择的地址，探针停在当前服务。", "http", "确认应用最终连接的域名。如果跳到另一个服务，请单独检查该域名。"),
	"http_other":        note("服务回应了匿名请求", "探针收到 HTTP 4xx 响应。API 根路径可能返回 404，或不允许 HEAD 而返回 405。", "http", "核对应用实际访问的服务域名、路径和权限。仅凭根路径的状态码无法判断应用是否可用。"),
	"http_auth":         note("网站要求登录", "匿名请求收到了 401，说明已经收到 HTTP 响应。没有测试应用自己的登录凭据。", "http", "在原应用内检查登录状态。请勿把密钥粘贴到目标地址里。"),
	"http_forbidden":    note("网站拒绝了匿名请求", "探针收到了 HTTP 403。应用自己的身份、权限和请求路径仍未验证。", "http", "核对应用的登录状态和服务访问权限。", "如果只有特定网络遇到问题，可以请管理员核对访问策略。"),
	"http_rate":         note("网站要求降低请求频率", "独立请求收到了 HTTP 429。", "http", "暂停重复测试，按服务商建议稍后再试。"),
	"http_server":       note("网站或网关返回服务错误", "已收到 HTTP 5xx 响应，服务或中间网关可能暂时不可用。", "http", "先查看服务状态，稍后再试。", "比较不同连接路径是否返回相同的状态码。"),
	"ws_route_diff":     note("只有部分路径能升级 WebSocket", "普通 HTTP 请求都有响应，但同一路径的 WebSocket 握手结果跟随代理选择而变化。", "ws", "核对应用是否继承了系统或终端的代理。", "请管理员确认相关代理支持 WebSocket 升级并保留必要请求头。"),
	"ws_redirect":       note("WebSocket 请求被重定向", "普通请求有响应，升级请求却收到跳转。为避免跳转到其他网站，探针未跟随。", "ws", "核对 WebSocket 路径、末尾斜杠和反向代理的重写规则。"),
	"ws_not_upgraded":   note("WebSocket 没有完成升级", "收到普通 HTTP 响应，未完成 WebSocket 握手。", "ws", "先确认路径是服务方公布的 WebSocket 入口。", "检查反向代理的 Upgrade 和 Connection 头转发规则。"),
	"ws_invalid":        note("WebSocket 握手响应无效", "服务器返回 101，但升级响应头或握手校验值不匹配。", "ws", "请服务端维护者核对 WebSocket 入口和代理转发设置。"),
	"ws_auth":           note("WebSocket 匿名握手受限", "握手请求收到了认证或拒绝响应，带登录信息的应用仍需单独验证。", "ws", "核对路径是否需要登录、授权或特定来源。不要把令牌放进测试路径。"),
	"ws_path":           note("未找到 WebSocket 入口", "升级请求没有命中有效路径。", "ws", "核对域名、端口和服务端公布的 WebSocket 路径。"),
	"ws_failed":         note("WebSocket 握手未完成", "普通请求已收到响应，新的 WebSocket 连接未能完成握手。", "ws", "检查路径、代理和应用所需的认证方式。"),
	"reached":           note("探针已收到 HTTP 响应", "已测试的路径可以收到 HTTP 响应。应用自身的登录、请求和长连接仍需单独确认。", "app", "回到出问题的应用重试一次，留意它的具体错误信息。", "如果问题持续，记录启动方式，并用下方的脱敏报告反馈。"),
	"browser_diff":      note("浏览器与探针的结果不同", "你反馈浏览器打不开，但独立请求收到了 HTTP 响应。", "app", "请确认浏览器打开的是同一服务。", "检查浏览器的代理、加密 DNS、扩展和证书设置。"),
	"incomplete":        note("本轮没有足够的连接证据", "没有得到可用的 HTTP 响应，无法进一步判断。", "app", "确认目标服务与应用设置一致，再重试一次。"),
}

var aliases = map[string]string{
	"tls_timeout": "tls_failed", "tls_refused": "tls_failed",
	"http_timeout": "http_failed", "http_refused": "http_failed",
	"ws_transport": "ws_failed", "ws_timeout": "ws_failed", "ws_refused": "ws_failed",
	"dns_refused": "dns_failed",
}

func lookup(code string) (advice, bool) {
	if alias, ok := aliases[code]; ok {
		code = alias
	}
	a, ok := catalog[code]
	return a, ok
}

func Label(code string) string {
	if a, ok := lookup(code); ok {
		return a.title
	}
	switch code {
	case "dns_via_proxy":
		return "由代理解析目标；未单独验证 DNS"
	case "ip_literal":
		return "输入为 IP，无需解析"
	}
	return ""
}
