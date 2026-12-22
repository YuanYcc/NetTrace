package validation

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/netip"
	"strings"
	"testing"

	"github.com/gorilla/websocket"
	"nettrace/internal/adapter"
	"nettrace/internal/engine"
	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func TestG01DNSIsolation(t *testing.T) {
	l := setup(t)
	u := strings.Replace(l.serve(t, nil), "127.0.0.1", "local.test", 1)
	j := job(t, u, "")
	ok := run(j, l, adapter.Snapshot{}, "windows", resolver{ips: []netip.Addr{netip.MustParseAddr("127.0.0.1")}})
	err := run(j, l, adapter.Snapshot{}, "wsl", resolver{err: context.DeadlineExceeded})
	check(t, "reached", ok)
	check(t, "dns_timeout", ok, err)
	r := err.Routes[0]
	if r.TCP.State != probe.Skip || r.TLS.State != probe.Skip {
		t.Fatal("unperformed checks must be skipped")
	}
	f := engine.Analyze(model.Report{Environments: []model.Environment{ok, err}})
	if f[0].Environment != "wsl" {
		t.Fatal("lost failure location")
	}
}

func TestG02G12LoopbackProxy(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	j := job(t, u, "")
	host := run(j, l, proxyConfig(tunnel(t, u, 200)), "windows", nil)
	wsl := run(j, l, proxyConfig(unused(t)), "wsl", nil)
	// Different local ports test the rule only. This is not a WSL networking simulation.
	check(t, "reached", host)
	check(t, "proxy_refused", wsl)
	check(t, "wsl_proxy_loopback", host, wsl)
	if wsl.Routes[1].TCP.Code != "proxy_refused" {
		t.Fatal("wrong stage")
	}
}

func TestG03G04ProxyStatus(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	for _, tc := range []struct {
		status int
		label  string
	}{{407, "proxy_auth"}, {504, "proxy_upstream"}, {403, "proxy_denied"}, {405, "proxy_tunnel"}} {
		cfg := proxyConfig(tunnel(t, u, tc.status))
		j := job(t, u, "")
		env := run(j, l, cfg, "linux", nil)
		check(t, tc.label, env)
		r := env.Routes[1]
		if r.Proxy.HTTP != tc.status || r.TLS.State != probe.Skip || r.HTTP.State != probe.Skip {
			t.Fatal("did not isolate proxy response")
		}
		if tc.status == 504 {
			cfg.Candidates[0].Bypassed = true
			check(t, "reached", run(j, l, cfg, "linux", nil))
			j.Policy = "all"
			check(t, "proxy_bypass_diff", run(j, l, cfg, "linux", nil))
		}
	}
}

func TestG05G06G10CertificateFailures(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	j := job(t, u, "")
	check(t, "tls_untrusted", run(j, &lab{roots: x509.NewCertPool()}, adapter.Snapshot{}, "linux", nil))
	l.cert.Store(l.chain(t, "local.test", true))
	check(t, "tls_time", run(j, l, adapter.Snapshot{}, "linux", nil))
	l.cert.Store(l.chain(t, "other.test", false))
	check(t, "tls_hostname", run(j, l, adapter.Snapshot{}, "linux", nil))
	l.cert.Store(l.chain(t, "local.test", false))
	check(t, "reached", run(j, l, adapter.Snapshot{}, "linux", nil))
}

func TestG07G08Upgrades(t *testing.T) {
	l := setup(t)
	up := websocket.Upgrader{}
	u := l.serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" {
			w.WriteHeader(200)
			return
		}
		switch r.URL.Path {
		case "/socket":
			c, e := up.Upgrade(w, r, nil)
			if e == nil {
				c.Close()
			}
		case "/socket/":
			http.Redirect(w, r, "/socket", 302)
		case "/page":
			w.WriteHeader(200)
		case "/invalid":
			w.Header().Set("Connection", "Upgrade")
			w.Header().Set("Upgrade", "websocket")
			w.Header().Set("Sec-WebSocket-Accept", "invalid")
			w.WriteHeader(101)
		case "/blocked":
			w.WriteHeader(401)
		default:
			http.NotFound(w, r)
		}
	})
	for _, tc := range []struct {
		path, code, state string
		status            int
	}{
		{"", "reached", "skip", 0}, {"/socket", "reached", "ok", 101}, {"/socket/", "ws_redirect", "fail", 302}, {"/page", "ws_not_upgraded", "fail", 200}, {"/invalid", "ws_invalid", "fail", 101}, {"/missing", "ws_path", "fail", 404}, {"/blocked", "ws_auth", "notice", 401},
	} {
		env := run(job(t, u, tc.path), l, adapter.Snapshot{}, "linux", nil)
		check(t, tc.code, env)
		r := env.Routes[0]
		if r.WS.State != tc.state || r.WS.HTTP != tc.status || r.HTTP.HTTP != 200 {
			t.Fatalf("%s: %+v", tc.path, r)
		}
	}
}

func TestG11HTTPReachability(t *testing.T) {
	for _, tc := range []struct {
		status int
		code   string
	}{
		{200, "reached"}, {301, "http_redirect"}, {401, "http_auth"}, {403, "http_forbidden"}, {404, "http_other"}, {405, "http_other"}, {429, "http_rate"}, {502, "http_server"},
	} {
		t.Run(fmt.Sprint(tc.status), func(t *testing.T) {
			l := setup(t)
			u := l.serve(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status) })
			env := run(job(t, u, ""), l, adapter.Snapshot{}, "linux", nil)
			check(t, tc.code, env)
			if !env.Routes[0].Reached() || env.Routes[0].HTTP.HTTP != tc.status {
				t.Fatal("lost HTTP reachability")
			}
		})
	}
}

func TestG14RouteComparison(t *testing.T) {
	l := setup(t)
	// Separate local fixtures model two otherwise working access paths.
	var up websocket.Upgrader
	bad := l.serve(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(200) })
	good := l.serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/socket" {
			w.WriteHeader(200)
			return
		}
		conn, err := up.Upgrade(w, r, nil)
		if err == nil {
			conn.Close()
		}
	})
	a := run(job(t, bad, "/socket"), l, adapter.Snapshot{}, "windows", nil)
	b := run(job(t, good, "/socket"), l, proxyConfig(tunnel(t, good, 200)), "windows", nil)
	r := b.Routes[1]
	r.Name = "system"
	a.Routes = append(a.Routes, r)
	a.Config.Notes = []string{"system_env_diff"}
	check(t, "ws_route_diff", a)
	a.Routes[0].WS = r.WS
	check(t, "system_env_diff", a)
}

func TestNoProbeClaimsAppSuccess(t *testing.T) {
	l := setup(t)
	ok := run(job(t, l.serve(t, nil), ""), l, adapter.Snapshot{}, "linux", nil)
	ok.Observed.State = "observed"
	f := engine.Analyze(model.Report{Environments: []model.Environment{ok}})
	if len(f) != 1 || f[0].Code != "reached" || !strings.Contains(f[0].Title, "探针") {
		t.Fatal("inappropriate attribution")
	}
}

func TestNoUntrustedTLSFallback(t *testing.T) {
	l := setup(t)
	c := l.cert.Load()
	l.cert.Store(&tls.Certificate{PrivateKey: c.PrivateKey, Certificate: c.Certificate[:1]})
	env := run(job(t, l.serve(t, nil), "/socket"), l, adapter.Snapshot{}, "linux", nil)
	check(t, "tls_untrusted", env)
	if env.Routes[0].WS.State != probe.Skip {
		t.Fatal("never retry without valid TLS")
	}
}
