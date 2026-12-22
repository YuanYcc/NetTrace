// Package probe makes bounded, credential-free requests to one user-selected service.
// No raw network or configuration error belongs in a Result.
package probe

import (
	"errors"
	"net"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/net/idna"
)

var (
	ErrTarget   = errors.New("请输入有效的域名或 HTTP(S) 地址，不能包含用户名或密码")
	ErrWS       = errors.New("WebSocket 路径必须以单个 / 开头，不能包含参数、令牌或片段")
	pathPattern = regexp.MustCompile(`^/[a-zA-Z0-9._~!$&'()*+,=:@/-]{0,255}$`)
)

// Target is an origin only. A user must separately opt into a WebSocket path.
type Target struct {
	Scheme  string
	Host    string
	Port    uint16
	Trimmed bool
}

func (t Target) Authority() string { return net.JoinHostPort(t.Host, strconv.Itoa(int(t.Port))) }

func (t Target) Origin() string {
	host := t.Authority()
	if (t.Scheme == "https" && t.Port == 443) || (t.Scheme == "http" && t.Port == 80) {
		host = t.Host
		if strings.Contains(host, ":") {
			host = "[" + host + "]"
		}
	}
	return t.Scheme + "://" + host
}

func ParseTarget(raw string) (Target, error) {
	s := strings.TrimSpace(raw)
	if len(s) == 0 || len(s) > 2048 || strings.ContainsAny(s, `\`) || strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return Target{}, ErrTarget
	}
	if addr, err := netip.ParseAddr(s); err == nil && addr.Is6() {
		s = "[" + s + "]"
	}
	if head, _, _ := strings.Cut(s, "/"); !strings.HasSuffix(head, ":") || !strings.HasPrefix(s, head+"//") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.User != nil || u.Hostname() == "" || strings.HasSuffix(u.Host, ":") || (u.Scheme != "http" && u.Scheme != "https") {
		return Target{}, ErrTarget
	}
	h := strings.TrimSuffix(u.Hostname(), ".")
	if ip, err := netip.ParseAddr(h); err == nil {
		if ip.Zone() != "" {
			return Target{}, ErrTarget
		}
		h = ip.String()
	} else {
		if strings.ContainsAny(h, "[]:") || strings.ContainsAny(u.Host, "[]") {
			return Target{}, ErrTarget
		}
		h, err = idna.Lookup.ToASCII(h)
		if err != nil || len(h) > 253 || strings.Trim(h, "0123456789.") == "" {
			return Target{}, ErrTarget
		}
		for _, l := range strings.Split(h, ".") {
			if len(l) == 0 || len(l) > 63 || l[0] == '-' || l[len(l)-1] == '-' {
				return Target{}, ErrTarget
			}
		}
	}
	p := uint64(443)
	if u.Scheme == "http" {
		p = 80
	}
	if port := u.Port(); port != "" {
		p, err = strconv.ParseUint(port, 10, 16)
		if err != nil || p == 0 {
			return Target{}, ErrTarget
		}
	}
	return Target{u.Scheme, h, uint16(p), (u.Path != "" && u.Path != "/") || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery}, nil
}

func CheckWSPath(s string) error {
	if s != "" && (!pathPattern.MatchString(s) || strings.HasPrefix(s, "//") || strings.Contains(s, "..")) {
		return ErrWS
	}
	return nil
}
