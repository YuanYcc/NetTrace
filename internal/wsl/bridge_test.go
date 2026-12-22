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
	e.Routes[0].DNS.Code = "token"
	if valid(e) {
		t.Fatal("arbitrary code")
	}
}
