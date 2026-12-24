package probe

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"testing"
	"time"
)

type testResolver struct {
	calls []string
	ips   []netip.Addr
	err   error
}

func (r *testResolver) LookupNetIP(_ context.Context, _, host string) ([]netip.Addr, error) {
	r.calls = append(r.calls, host)
	return r.ips, r.err
}

type socksRecord struct {
	methods []byte
	address string
	host    string
	err     error
}

// This loopback-only stub responds to one SOCKS tunnel, never opens a target
// socket or accepts credentials. .test hosts and DNS answers are synthetic.
func socksFixture(t *testing.T) (string, <-chan socksRecord) {
	t.Helper()
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	ch := make(chan socksRecord, 1)
	go func() {
		var r socksRecord
		defer func() { ch <- r }()
		c, err := l.Accept()
		if err != nil {
			r.err = err
			return
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(3 * time.Second))
		read := func(buf []byte) bool {
			_, r.err = io.ReadFull(c, buf)
			return r.err == nil
		}
		h := make([]byte, 2)
		if !read(h) {
			return
		}
		if h[0] != 5 {
			r.err = fmt.Errorf("bad greeting")
			return
		}
		r.methods = make([]byte, int(h[1]))
		if !read(r.methods) {
			return
		}
		if !slices.Equal(r.methods, []byte{0}) {
			r.err = fmt.Errorf("unexpected auth")
			return
		}
		_, r.err = c.Write([]byte{5, 0})
		if r.err != nil {
			return
		}
		head := make([]byte, 4)
		if !read(head) {
			return
		}
		if head[0] != 5 || head[1] != 1 {
			r.err = fmt.Errorf("bad command")
			return
		}
		var host string
		switch head[3] {
		case 1, 4:
			n := 4
			if head[3] == 4 {
				n = 16
			}
			buf := make([]byte, n)
			if !read(buf) {
				return
			}
			host = net.IP(buf).String()
		case 3:
			if !read(h[:1]) {
				return
			}
			buf := make([]byte, int(h[0]))
			if !read(buf) {
				return
			}
			host = string(buf)
		default:
			r.err = fmt.Errorf("bad address type")
			return
		}
		if !read(h) {
			return
		}
		r.address = net.JoinHostPort(host, fmt.Sprint(binary.BigEndian.Uint16(h)))
		_, r.err = c.Write([]byte{5, 0, 0, 1, 127, 0, 0, 1, 0, 0})
		if r.err != nil {
			return
		}
		req, err := http.ReadRequest(bufio.NewReader(c))
		if err != nil {
			r.err = err
			return
		}
		r.host = req.Host
		if req.Method != "HEAD" || req.URL.Path != "/" || req.Header.Get("Authorization") != "" || req.Header.Get("Proxy-Authorization") != "" {
			r.err = fmt.Errorf("unexpected target request")
			return
		}
		_, r.err = io.WriteString(c, "HTTP/1.1 204 No Content\r\nConnection: close\r\n\r\n")
	}()
	return l.Addr().String(), ch
}

func TestSOCKSTargetDNS(t *testing.T) {
	tests := []struct {
		name, scheme, host, mode, state, code, wire string
		err                                         error
		ips                                         []netip.Addr
		lookup                                      bool
	}{
		{"local ipv4", "socks5", "local.test", "local", OK, "", "192.0.2.10:80", nil, []netip.Addr{netip.MustParseAddr("192.0.2.10")}, true},
		{"local ipv6", "socks5", "local.test", "local", OK, "", "[2001:db8::1]:80", nil, []netip.Addr{netip.MustParseAddr("2001:db8::1")}, true},
		{"local failure", "socks5", "local.test", "local", Fail, "target_dns_failed", "", fmt.Errorf("private DNS error"), nil, true},
		{"local timeout", "socks5", "local.test", "local", Fail, "target_dns_timeout", "", context.DeadlineExceeded, nil, true},
		{"remote despite local failure", "socks5h", "local.test", "proxy", Skip, "dns_via_proxy", "local.test:80", fmt.Errorf("must not resolve"), nil, false},
		{"literal local", "socks5", "192.0.2.11", "local", Skip, "ip_literal", "192.0.2.11:80", fmt.Errorf("must not resolve"), nil, false},
		{"literal remote", "socks5h", "192.0.2.11", "proxy", Skip, "ip_literal", "192.0.2.11:80", fmt.Errorf("must not resolve"), nil, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			endpoint, observed := socksFixture(t)
			resolver := &testResolver{ips: tc.ips, err: tc.err}
			target, err := ParseTarget("http://" + tc.host)
			if err != nil {
				t.Fatal(err)
			}
			c := Client{Resolver: resolver, Timeout: 2 * time.Second}
			route := Route{Name: "env", Proxy: tc.scheme + "://local-user:local-secret@" + endpoint}
			result := c.Prepare(t.Context(), target, route, "").Run(t.Context())
			if result.DNSMode != tc.mode || result.TargetDNS == nil || result.TargetDNS.State != tc.state || result.TargetDNS.Code != tc.code {
				t.Fatalf("wrong target DNS evidence: %+v", result)
			}
			if result.DNS.Code != "ip_literal" || result.TCP.State != OK {
				t.Fatalf("proxy endpoint proof lost: %+v", result)
			}
			if (len(resolver.calls) > 0) != tc.lookup || tc.lookup && !slices.Equal(resolver.calls, []string{tc.host}) {
				t.Fatalf("unexpected resolver calls %v", resolver.calls)
			}
			select {
			case record := <-observed:
				if tc.wire == "" {
					if record.address != "" || len(record.methods) != 0 || result.Proxy.State != Skip || result.HTTP.State != Skip {
						t.Fatalf("DNS fallback or target request: %+v %+v", record, result)
					}
				} else if record.err != nil || record.address != tc.wire || record.host != tc.host || result.HTTP.HTTP != 204 {
					t.Fatalf("unexpected wire evidence: %+v %+v", record, result)
				}
			case <-time.After(5 * time.Second):
				t.Fatal("fixture timed out")
			}
			data, _ := json.Marshal(result)
			for _, secret := range []string{"local-secret", "local-user", "private DNS error", tc.host, "192.0.2.10", "2001:db8::1", endpoint} {
				if strings.Contains(string(data), secret) {
					t.Fatalf("result leaks diagnostic input: %s", data)
				}
			}
		})
	}
}

func TestSOCKSProxyDNSFailureDoesNotResolveTarget(t *testing.T) {
	resolver := &testResolver{err: fmt.Errorf("local failure")}
	target, _ := ParseTarget("http://local.test")
	for _, scheme := range []string{"socks5", "socks5h"} {
		resolver.calls = nil
		c := Client{Resolver: resolver, Timeout: time.Second}
		r := c.Prepare(t.Context(), target, Route{Name: "env", Proxy: scheme + "://proxy.test"}, "").Run(t.Context())
		if !slices.Equal(resolver.calls, []string{"proxy.test"}) || r.DNS.Code != "proxy_dns" || r.TargetDNS.State != Skip || r.HTTP.State != Skip {
			t.Fatalf("lost proxy DNS failure: %+v", r)
		}
	}
}
