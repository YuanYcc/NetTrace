package probe

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1" // Required by the WebSocket opening handshake, RFC 6455 section 4.2.2.
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"

	"golang.org/x/net/proxy"
)

// Plan retains secrets only until the probe is complete. Only the Result is exported.
type Plan struct {
	client      Client
	target      Target
	endpoint    Target
	protocol    string
	socksTarget string
	wsPath      string
	initial     Result
}

func (p Plan) Peers() []netip.AddrPort { return p.initial.Peers }

// ProxyEndpoint strips credentials and discards all except a supported scheme and authority.
func ProxyEndpoint(raw string) (Target, string, error) {
	if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}
	u, e := url.Parse(raw)
	if e != nil || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return Target{}, "", ErrTarget
	}
	switch u.Scheme {
	case "http", "https":
		t, err := ParseTarget(u.Scheme + "://" + u.Host)
		return t, u.Scheme, err
	case "socks5", "socks5h":
		t, err := ParseTarget("http://" + u.Host)
		if u.Port() == "" {
			t.Port = 1080
		}
		return t, u.Scheme, err
	}
	return Target{}, "", ErrTarget
}

func (c Client) Prepare(ctx context.Context, t Target, r Route, wsPath string) Plan {
	if c.Timeout <= 0 {
		c.Timeout = 6 * time.Second
	}
	ctx, stop := context.WithTimeout(ctx, c.Timeout)
	defer stop()
	skip := Stage{State: Skip}
	p := Plan{client: c, target: t, endpoint: t, wsPath: wsPath, initial: Result{
		Name: r.Name, Bypassed: r.Bypassed, DNS: skip, TCP: skip, TLS: skip, Proxy: skip, HTTP: skip, WS: skip,
	}}
	if r.Name != "direct" {
		var err error
		p.endpoint, p.protocol, err = ProxyEndpoint(r.Proxy)
		if err != nil {
			p.initial.Proxy = Stage{State: Fail, Code: "proxy_config"}
			return p
		}
	}
	// Preserve curl/libcurl's local versus proxy-side target DNS semantics.
	// Neither variant supplies authentication or performs a direct target connection.
	switch p.protocol {
	case "socks5":
		p.initial.DNSMode = "local"
		p.initial.TargetDNS = &Stage{State: Skip}
	case "socks5h":
		p.initial.DNSMode = "proxy"
		p.initial.TargetDNS = &Stage{State: Skip, Code: "dns_via_proxy"}
		p.socksTarget = t.Authority()
		if _, err := netip.ParseAddr(t.Host); err == nil {
			p.initial.TargetDNS.Code = "ip_literal"
		}
	}
	p.initial.Peers, p.initial.DNS = c.lookup(ctx, p.endpoint)
	if p.protocol != "" {
		// Mixed DNS answers aren't evidence of a loopback-only proxy.
		p.initial.Loopback = len(p.initial.Peers) > 0
		for _, addr := range p.initial.Peers {
			if !addr.Addr().IsLoopback() {
				p.initial.Loopback = false
				break
			}
		}
		if p.initial.DNS.State == Fail {
			p.initial.DNS.Code = "proxy_dns"
		}
	}
	if p.initial.DNSMode == "local" && len(p.initial.Peers) > 0 && ctx.Err() == nil {
		peers, stage := c.lookup(ctx, t)
		if stage.State == Fail {
			if stage.Code == "dns_timeout" {
				stage.Code = "target_dns_timeout"
			} else {
				stage.Code = "target_dns_failed"
			}
		}
		p.initial.TargetDNS = &stage
		if len(peers) > 0 {
			// One sampled destination IP for a bounded SOCKS handshake; keep
			// original hostname for HTTP/TLS. Never export the selected IP.
			p.socksTarget = peers[0].String()
		}
	}
	return p
}

func (p Plan) Run(ctx context.Context) Result {
	r := p.initial
	if len(r.Peers) == 0 || ctx.Err() != nil {
		return r
	}
	p.exchange(ctx, &r, false)
	if p.wsPath != "" && ctx.Err() == nil && r.Reached() {
		if CheckWSPath(p.wsPath) != nil {
			r.WS = Stage{State: Fail, Code: "ws_path"}
			return r
		}
		// A separate socket avoids interpreting a failed HTTP upgrade as HTTP reachability.
		other := p.initial
		start := time.Now()
		p.exchange(ctx, &other, true)
		r.WS = other.WS
		if r.WS.State == Skip {
			r.WS = fail(start, "ws_transport")
		}
	}
	return r
}

func (p Plan) exchange(parent context.Context, r *Result, ws bool) {
	ctx, cancel := context.WithTimeout(parent, p.client.Timeout)
	defer cancel()
	start := time.Now()
	raw, err := dial(ctx, r.Peers, r)
	if err != nil {
		prefix := "tcp"
		if p.protocol != "" {
			prefix = "proxy"
		}
		r.TCP = fail(start, classify(prefix, err))
		return
	}
	r.TCP = pass(start)
	defer raw.Close()
	stop := context.AfterFunc(ctx, func() { raw.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if raw.SetDeadline(deadline) != nil {
		r.TCP = fail(start, "tcp_failed")
		return
	}
	conn := raw
	absolute := false
	if p.protocol != "" {
		start = time.Now()
		if p.protocol == "https" {
			conn, err = p.client.secure(ctx, conn, p.endpoint.Host)
			if err != nil {
				r.Proxy = fail(start, "proxy_tls")
				return
			}
		}
		switch {
		case p.protocol == "socks5" || p.protocol == "socks5h":
			if p.socksTarget == "" {
				// Proxy TCP may still be healthy. No address to tunnel to;
				// do not fall back to remote DNS after a local lookup failure.
				return
			}
			d, e := proxy.SOCKS5("tcp", p.endpoint.Authority(), nil, fixedConn{conn})
			if e != nil {
				r.Proxy = fail(start, "proxy_config")
				return
			}
			conn, err = d.(proxy.ContextDialer).DialContext(ctx, "tcp", p.socksTarget)
			if err != nil {
				r.Proxy = fail(start, "proxy_tunnel")
				return
			}
			r.Proxy = pass(start)
		case p.target.Scheme == "https":
			req := &http.Request{Method: "CONNECT", URL: &url.URL{Opaque: p.target.Authority()}, Host: p.target.Authority(), Header: baseHeaders()}
			response, e := send(conn, req, false)
			if e != nil {
				r.Proxy = fail(start, "proxy_tunnel")
				return
			}
			code := response.StatusCode
			r.Proxy = pass(start)
			if code != 200 {
				r.Proxy = fail(start, proxyReason(code))
			}
			r.Proxy.HTTP = code
			if code != 200 {
				return
			}
		default:
			// Forward proxies do not have a separate handshake. A TCP
			// connection alone does not verify that the proxy speaks HTTP.
			absolute = true
		}
	}
	if p.target.Scheme == "https" {
		start = time.Now()
		conn, err = p.client.secure(ctx, conn, p.target.Host)
		if err != nil {
			r.TLS = fail(start, classify("tls", err))
			return
		}
		r.TLS = pass(start)
	}
	start = time.Now()
	method, path := http.MethodHead, "/"
	if ws {
		method, path = http.MethodGet, p.wsPath
	}
	req, err := http.NewRequestWithContext(ctx, method, p.target.Origin()+path, nil)
	if err != nil {
		r.HTTP = fail(start, "http_failed")
		return
	}
	req.Header = baseHeaders()
	req.Close = !ws
	var key string
	if ws {
		var b [16]byte
		rand.Read(b[:])
		key = base64.StdEncoding.EncodeToString(b[:])
		req.Header.Set("Connection", "Upgrade")
		req.Header.Set("Upgrade", "websocket")
		req.Header.Set("Sec-WebSocket-Version", "13")
		req.Header.Set("Sec-WebSocket-Key", key)
	}
	res, e := send(conn, req, absolute)
	if e != nil {
		if ws {
			r.WS = fail(start, classify("ws", e))
		} else {
			r.HTTP = fail(start, classify("http", e))
		}
		return
	}
	if ws {
		r.WS = upgrade(res, key, start)
		return
	}
	code := res.StatusCode
	if code == http.StatusSwitchingProtocols {
		// This HEAD request did not ask to switch protocols.
		r.HTTP = fail(start, "http_failed")
		r.HTTP.HTTP = code
		return
	}
	if code == http.StatusProxyAuthRequired && absolute {
		r.Proxy = fail(start, "proxy_auth")
		r.Proxy.HTTP = code
		return
	}
	if absolute {
		r.Proxy = Stage{State: OK}
	}
	r.HTTP = pass(start)
	r.HTTP.HTTP = code
	switch {
	case code == http.StatusProxyAuthRequired:
		r.HTTP.State = Fail
		r.HTTP.Code = "proxy_auth"
		return
	case code == 401:
		r.HTTP.Code = "http_auth"
	case code == 403:
		r.HTTP.Code = "http_forbidden"
	case code == 429:
		r.HTTP.Code = "http_rate"
	case code >= 500:
		r.HTTP.Code = "http_server"
	case code >= 400:
		r.HTTP.Code = "http_other"
	case code >= 300:
		r.HTTP.Code = "http_redirect"
	}
	if r.HTTP.Code != "" {
		r.HTTP.State = Notice
	}
}

func baseHeaders() http.Header {
	return http.Header{"User-Agent": {"NetTrace (connectivity check)"}}
}

type fixedConn struct{ net.Conn }

func (f fixedConn) Dial(_, _ string) (net.Conn, error)                           { return f.Conn, nil }
func (f fixedConn) DialContext(_ context.Context, _, _ string) (net.Conn, error) { return f.Conn, nil }

func send(conn net.Conn, req *http.Request, absolute bool) (*http.Response, error) {
	var err error
	if absolute {
		err = req.WriteProxy(conn)
	} else {
		err = req.Write(conn)
	}
	if err != nil {
		return nil, err
	}
	// Never read bodies, follow redirects, retain headers or reuse the connection.
	reader := bufio.NewReader(io.LimitReader(conn, 32<<10))
	for range 4 {
		response, err := http.ReadResponse(reader, req)
		if err != nil {
			return nil, err
		}
		if response.StatusCode < 100 || response.StatusCode > 599 {
			return nil, errors.New("bad HTTP status")
		}
		if response.StatusCode == 101 || response.StatusCode >= 200 {
			return response, nil
		}
	}
	return nil, errors.New("too many informational responses")
}

func proxyReason(status int) string {
	switch status {
	case 407:
		return "proxy_auth"
	case 403:
		return "proxy_denied"
	case 502, 503, 504:
		return "proxy_upstream"
	default:
		return "proxy_tunnel"
	}
}

func upgrade(res *http.Response, key string, start time.Time) Stage {
	s := pass(start)
	s.HTTP = res.StatusCode
	switch {
	case s.HTTP == 101:
		digest := sha1.Sum([]byte(key + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
		if !strings.EqualFold(res.Header.Get("Upgrade"), "websocket") || !headerToken(res.Header, "Connection", "upgrade") ||
			res.Header.Get("Sec-WebSocket-Accept") != base64.StdEncoding.EncodeToString(digest[:]) {
			s.Code = "ws_invalid"
		}
	case s.HTTP == 401 || s.HTTP == 403 || s.HTTP == 407:
		s.Code = "ws_auth"
	case s.HTTP >= 300 && s.HTTP <= 399:
		s.Code = "ws_redirect"
	case s.HTTP == 404:
		s.Code = "ws_path"
	default:
		s.Code = "ws_not_upgraded"
	}
	if s.Code != "" {
		s.State = Fail
	}
	if s.Code == "ws_auth" {
		s.State = Notice
	}
	return s
}

func headerToken(h http.Header, name, value string) bool {
	for _, v := range h.Values(name) {
		for _, token := range strings.Split(v, ",") {
			if strings.EqualFold(strings.TrimSpace(token), value) {
				return true
			}
		}
	}
	return false
}
