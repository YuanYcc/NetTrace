package wsl

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nettrace/internal/model"
	"nettrace/internal/observe"
	"nettrace/internal/probe"
)

func TestCompanionValidatesRequest(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) }))
	defer s.Close()
	r := model.Request{App: "custom", Policy: "direct", Target: s.URL}
	data, _ := json.Marshal(r)
	var b bytes.Buffer
	if err := Serve(context.Background(), bytes.NewReader(data), &b); err != nil {
		t.Fatal(err)
	}
	var e model.Environment
	if json.Unmarshal(b.Bytes(), &e) != nil || !valid(e) || e.Routes[0].HTTP.HTTP != 200 {
		t.Fatal(b.String())
	}
	r.Target += "/private?token=SECRET"
	data, _ = json.Marshal(r)
	if Serve(context.Background(), bytes.NewReader(data), &b) == nil {
		t.Fatal("raw URL accepted")
	}
	r.App = "git"
	r.Target = s.URL
	r.RepoPath = "/private-repo"
	data, _ = json.Marshal(r)
	if Serve(context.Background(), bytes.NewReader(data), &b) == nil {
		t.Fatal("foreign host repository scope accepted")
	}
	if strings.Contains(b.String(), "SECRET") {
		t.Fatal("leak")
	}
}

func TestRejectUntrustedFields(t *testing.T) {
	ok := probe.Stage{State: "ok"}
	e := model.Environment{Kind: "wsl", Observed: observe.Result{State: "disabled"}, Routes: []probe.Result{{Name: "direct", DNS: ok, TCP: ok, TLS: ok, HTTP: ok, WS: ok, Proxy: ok}}}
	if !valid(e) {
		t.Fatal("invalid fixture")
	}
	for _, s := range []string{"C:\\Users\\SECRET", "tcp_failed env", "proxy\r\n", "DATA", ""} {
		e.Routes[0].Name = s
		if valid(e) {
			t.Fatalf("unsafe value %q", s)
		}
	}
	e.Routes[0].Name = "direct"
	e.Config.Notes = []string{"user@internal.example"}
	if valid(e) {
		t.Fatal("arbitrary note")
	}
	e.Config.Notes = nil
	for _, invalidScope := range []string{"repository", "C:/Users/secret", "other"} {
		e.Config.GitContext = invalidScope
		if valid(e) {
			t.Fatal("invalid guest config scope accepted")
		}
	}
	e.Config.GitContext = "process"
	if !valid(e) {
		t.Fatal("valid guest Git context rejected")
	}
	e.Config.GitContext = ""
	e.Routes[0].DNS.Code = "token"
	if valid(e) {
		t.Fatal("arbitrary code")
	}
}

func TestSOCKSDNSBoundary(t *testing.T) {
	ok := probe.Stage{State: probe.OK}
	r := probe.Result{Name: "env", DNS: ok, TCP: ok, Proxy: ok, TLS: ok, HTTP: ok, WS: ok, DNSMode: "proxy", TargetDNS: &probe.Stage{State: probe.Skip, Code: "dns_via_proxy"}}
	e := model.Environment{Kind: "wsl", Observed: observe.Result{State: "disabled"}, Routes: []probe.Result{r}}
	if !valid(e) {
		t.Fatal("valid SOCKS5H result rejected")
	}
	for _, bad := range []probe.Result{
		{Name: "env", DNS: ok, TCP: ok, Proxy: ok, TLS: ok, HTTP: ok, WS: ok, DNSMode: "secret path", TargetDNS: r.TargetDNS},
		{Name: "env", DNS: ok, TCP: ok, Proxy: ok, TLS: ok, HTTP: ok, WS: ok, DNSMode: "local", TargetDNS: &probe.Stage{State: probe.Fail, Code: "private host"}},
		{Name: "env", DNS: ok, TCP: ok, Proxy: ok, TLS: ok, HTTP: ok, WS: ok, DNSMode: "proxy", TargetDNS: &probe.Stage{State: probe.OK}},
		{Name: "env", DNS: ok, TCP: ok, Proxy: ok, TLS: ok, HTTP: ok, WS: ok, DNSMode: "local", TargetDNS: &probe.Stage{State: probe.OK, Code: "target_dns_failed"}},
	} {
		e.Routes[0] = bad
		if valid(e) {
			t.Fatalf("accepted unsafe target DNS: %+v", bad)
		}
	}
}
