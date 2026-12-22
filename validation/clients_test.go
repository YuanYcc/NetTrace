//go:build clientcases

package validation

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"nettrace/internal/adapter"
	"nettrace/internal/model"
)

// Run each original client in a temporary home, with no inherited proxy/CA configuration,
// credential helpers, login state or developer options.
func client(t *testing.T, expected string, env []string, bin string, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append([]string{"HOME=" + t.TempDir(), "PATH=" + os.Getenv("PATH"), "LC_ALL=C", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_NOSYSTEM=1"}, env...)
	b, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		t.Fatal("client timeout")
	}
	if expected == "" {
		if err != nil {
			t.Fatalf("expected success from %s, got %s, %s", bin, err, b)
		}
	} else if err == nil || !strings.Contains(strings.ToLower(string(b)), strings.ToLower(expected)) {
		t.Fatalf("expected %s to fail with %s, got %v, %s", bin, expected, err, b)
	}
}

func reqPython() string {
	if p := os.Getenv("NETTRACE_REQUESTS_PYTHON"); p != "" {
		return p
	}
	return "/usr/bin/python3"
}

func TestClientC01GitCAFile(t *testing.T) {
	l := setup(t)
	u := l.serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repo.git/info/refs":
			w.Header().Set("Content-Type", "text/plain")
			w.WriteHeader(200)
		case "/repo.git/HEAD":
			fmt.Fprint(w, "ref: refs/heads/main\n")
		default:
			w.WriteHeader(200)
		}
	})
	home := t.TempDir()
	cfg := filepath.Join(home, "gitconfig")
	t.Chdir(home)
	t.Setenv("GIT_CONFIG_GLOBAL", cfg)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_SSL_CAINFO", "")
	t.Setenv("GIT_SSL_NO_VERIFY", "")
	for _, bad := range []bool{true, false} {
		ca, want, errText := l.caPath, "reached", ""
		if bad {
			ca += ".typo"
			want = "cert_missing"
			errText = "CA"
		}
		must(t, os.WriteFile(cfg, []byte("[http]\n\tsslCAInfo = "+ca+"\n"), 0600))
		client(t, errText, []string{"GIT_CONFIG_GLOBAL=" + cfg}, "git", "ls-remote", u+"/repo.git")
		j, e := (model.Request{App: "git", Target: u, Policy: "direct"}).Validate()
		must(t, e)
		snap := adapter.Inspect(context.Background(), j.Spec, j.Service)
		if len(snap.Certs) == 0 || snap.Certs[len(snap.Certs)-1].Source != "http.sslCAInfo" {
			t.Fatal("missing source")
		}
		check(t, want, run(j, l, snap, "linux", nil))
	}
}

func TestClientC02NodeAddressFamily(t *testing.T) {
	l := setup(t)
	u := httpServer(t, func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "ok") })
	u = strings.Replace(u, "127.0.0.1", "localhost", 1)
	script := `require("http").get(process.argv[1],{family:+process.argv[2]},r=>{r.resume(); if(r.statusCode!==200)process.exit(2)}).on("error",e=>{console.error(e.code);process.exit(1)})`
	client(t, "ECONNREFUSED", nil, "node", "-e", script, u, "6")
	client(t, "", nil, "node", "-e", script, u, "4")
	j := job(t, u, "")
	bad := run(j, l, adapter.Snapshot{}, "linux", nil)
	check(t, "ipv6_failed", bad)
	if bad.Routes[0].IPv4 != "ok" || bad.Routes[0].IPv6 != "tcp_refused" {
		t.Fatal("families not isolated")
	}
	// With both listeners present the same dual-stack probe must be clean.
	ln, e := net.Listen("tcp6", fmt.Sprintf("[::1]:%d", j.Service.Port))
	must(t, e)
	s := http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })}
	go s.Serve(ln)
	defer s.Close()
	client(t, "", nil, "node", "-e", script, u, "6")
	check(t, "reached", run(j, l, adapter.Snapshot{}, "linux", nil))
}

func TestClientC03RequestsHostname(t *testing.T) {
	l := setup(t)
	l.cert.Store(l.chain(t, "localhost", false))
	u := l.serve(t, nil)
	script := `import requests,sys; assert requests.get(sys.argv[1],headers={'Host':'localhost'},verify=sys.argv[2],timeout=3).status_code==200`
	client(t, "certificate verify failed", nil, reqPython(), "-c", script, u, l.caPath)
	check(t, "tls_hostname", run(job(t, u, ""), l, adapter.Snapshot{}, "linux", nil))
	good := strings.Replace(u, "127.0.0.1", "localhost", 1)
	client(t, "", nil, reqPython(), "-c", script, good, l.caPath)
	// Localhost has no v6 listener. Isolate host verification from the separate C02 family check.
	ev := run(job(t, good, ""), l, adapter.Snapshot{}, "linux", nil)
	if ev.Routes[0].TLS.State != "ok" || !ev.Routes[0].Reached() {
		t.Fatal("normal name did not pass")
	}
}

func curl(t *testing.T, l *lab, u, p, expected string) {
	t.Helper()
	client(t, expected, nil, "curl", "--disable", "--silent", "--show-error", "--fail", "--max-time", "4", "--cacert", l.caPath, "--proxy-cacert", l.caPath, "--proxy", p, u)
}

func TestClientC04CurlProxyScheme(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	p := tunnel(t, u, 200)
	broken := strings.Replace(p, "http:", "https:", 1)
	j := job(t, u, "")
	curl(t, l, u, broken, "ssl")
	check(t, "proxy_tls", run(j, l, proxyConfig(broken), "linux", nil))
	curl(t, l, u, p, "")
	check(t, "reached", run(j, l, proxyConfig(p), "linux", nil))
}

const nodeHTTPS = `if(process.argv[2])process.env.NODE_EXTRA_CA_CERTS=process.argv[2];
require("https").get(process.argv[1],r=>{r.resume();if(r.statusCode!==200)process.exit(2)}).on("error",e=>{console.error(e.code);process.exit(1)})`

func trustControl(t *testing.T, l *lab, u string) {
	t.Helper()
	j := job(t, u, "")
	check(t, "tls_untrusted", run(j, &lab{roots: x509.NewCertPool()}, adapter.Snapshot{}, "linux", nil))
	check(t, "reached", run(j, l, adapter.Snapshot{}, "linux", nil))
}

func TestClientC05NodeStartupTrust(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	client(t, "UNABLE_TO_GET_ISSUER_CERT_LOCALLY", nil, "node", "-e", nodeHTTPS, u, l.caPath)
	client(t, "", []string{"NODE_EXTRA_CA_CERTS=" + l.caPath}, "node", "-e", nodeHTTPS, u, l.caPath)
	trustControl(t, l, u)
}

func TestClientC06RequestsPreparedTrust(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	env := []string{"REQUESTS_CA_BUNDLE=" + l.caPath}
	script := `import requests,sys
s=requests.Session()
r=s.prepare_request(requests.Request("GET",sys.argv[1]))
args=s.merge_environment_settings(r.url,{},None,None,None) if sys.argv[2]=='merge' else {}
assert s.send(r,timeout=3,**args).status_code==200`
	client(t, "certificate verify failed", env, reqPython(), "-c", script, u, "omit")
	client(t, "", env, reqPython(), "-c", script, u, "merge")
	trustControl(t, l, u)
}

func TestClientC07HTTPXProxy(t *testing.T) {
	l := setup(t)
	u := httpServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	p := unused(t)
	env := []string{"http_proxy=" + p}
	script := `import asyncio,sys,httpx
async def run():
    async with httpx.AsyncClient(trust_env=sys.argv[2]=='true',timeout=3.0) as c:
        assert (await c.get(sys.argv[1])).status_code==200
asyncio.run(run())`
	client(t, "ConnectError", env, "python3", "-c", script, u, "true")
	client(t, "", env, "python3", "-c", script, u, "false")
	j := job(t, u, "")
	check(t, "proxy_refused", run(j, l, proxyConfig(p), "linux", nil))
	check(t, "reached", run(j, l, adapter.Snapshot{}, "linux", nil))
}

func TestClientC08GorillaOrigin(t *testing.T) {
	l := setup(t)
	var required atomic.Bool
	required.Store(true)
	upgrade := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return !required.Load() || r.Header.Get("Origin") == "https://"+r.Host }}
	u := l.serve(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/socket" {
			w.WriteHeader(200)
			return
		}
		c, e := upgrade.Upgrade(w, r, nil)
		if e == nil {
			c.Close()
		}
	})
	d := websocket.Dialer{TLSClientConfig: &tls.Config{RootCAs: l.roots}, HandshakeTimeout: 3 * time.Second}
	addr := "wss" + strings.TrimPrefix(u, "https") + "/socket"
	_, res, e := d.Dial(addr, nil)
	if e == nil || res == nil || res.StatusCode != 403 {
		t.Fatal("expected 403")
	}
	res.Body.Close()
	j := job(t, u, "/socket")
	broken := run(j, l, adapter.Snapshot{}, "linux", nil)
	check(t, "ws_auth", broken)
	if broken.Routes[0].WS.HTTP != 403 || broken.Routes[0].HTTP.HTTP != 200 {
		t.Fatal("wrong stage")
	}
	conn, _, e := d.Dial(addr, http.Header{"Origin": []string{u}})
	must(t, e)
	conn.Close()
	required.Store(false)
	good := run(j, l, adapter.Snapshot{}, "linux", nil)
	check(t, "reached", good)
	if good.Routes[0].WS.HTTP != 101 {
		t.Fatal("missing validated upgrade")
	}
}

func TestClientC09CurlCONNECT(t *testing.T) {
	l := setup(t)
	u := l.serve(t, nil)
	p := tunnel(t, u, 405)
	curl(t, l, u, p, "405")
	j := job(t, u, "")
	broken := run(j, l, proxyConfig(p), "linux", nil)
	check(t, "proxy_tunnel", broken)
	route := broken.Routes[1]
	if route.Proxy.HTTP != 405 || route.TLS.State != "skip" || route.HTTP.HTTP != 0 {
		t.Fatalf("not a CONNECT error: %+v", route)
	}
	curl(t, l, u, "", "")
	check(t, "reached", run(j, l, adapter.Snapshot{}, "linux", nil))
}

func TestClientC10NodeMissingIntermediate(t *testing.T) {
	l := setup(t)
	full := l.cert.Load()
	l.cert.Store(&tls.Certificate{Certificate: full.Certificate[:1], PrivateKey: full.PrivateKey})
	u := l.serve(t, nil)
	j := job(t, u, "")
	env := []string{"NODE_EXTRA_CA_CERTS=" + l.caPath}
	client(t, "UNABLE_TO_VERIFY_LEAF_SIGNATURE", env, "node", "-e", nodeHTTPS, u)
	check(t, "tls_untrusted", run(j, l, adapter.Snapshot{}, "linux", nil))
	l.cert.Store(full)
	client(t, "", env, "node", "-e", nodeHTTPS, u)
	check(t, "reached", run(j, l, adapter.Snapshot{}, "linux", nil))
}

// Additional check, separate from the ten frozen cases in docs/gate.md.
func TestSupplementNodeWSPath(t *testing.T) {
	l := setup(t)
	up := websocket.Upgrader{}
	u := l.serve(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodHead:
			w.WriteHeader(200)
		case r.URL.Path == "/console":
			c, e := up.Upgrade(w, r, nil)
			if e == nil {
				c.Close()
			}
		default:
			http.NotFound(w, r)
		}
	})
	script := "const WS=require('ws'); const ws=new WS(process.argv[1],{ca:require('fs').readFileSync(process.argv[2])});ws.on('open',()=>ws.close());ws.on('error',e=>{console.error(e.message);process.exit(1)})"
	wsOrigin := "wss" + strings.TrimPrefix(u, "https")
	wrong := fmt.Sprintf("/console:%d", job(t, u, "").Service.Port)
	client(t, "404", nil, "node", "-e", script, wsOrigin+wrong, l.caPath)
	check(t, "ws_path", run(job(t, u, wrong), l, adapter.Snapshot{}, "linux", nil))
	client(t, "", nil, "node", "-e", script, wsOrigin+"/console", l.caPath)
	check(t, "reached", run(job(t, u, "/console"), l, adapter.Snapshot{}, "linux", nil))
}
