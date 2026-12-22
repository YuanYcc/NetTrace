//go:build windows && wslbundle && wsllive

package wsl

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"nettrace/internal/engine"
	"nettrace/internal/model"
)

func TestWindowsAndWSL2(t *testing.T) {
	const distro = "NetTrace-Test-Disposable"
	if !slices.Contains(Distributions(), distro) {
		t.Fatal("WSL 2 test distribution was not detected")
	}
	ctx, stop := context.WithTimeout(t.Context(), 75*time.Second)
	defer stop()
	service := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" || r.URL.Path != "/" {
			t.Error("bad HTTP method or target")
		}
		w.WriteHeader(204)
	}))
	defer service.Close()
	job, err := (model.Request{App: "codex", Target: service.URL, Policy: "direct", Watch: 2, Timeout: 3, Distro: distro}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	code, err := os.ReadFile("testdata/service.bin")
	if err != nil {
		t.Fatal(err)
	}
	cmd := command(ctx, distro)
	if cmd == nil {
		t.Fatal("wsl.exe is unavailable")
	}
	cmd.Stdin = io.MultiReader(strings.NewReader(fmt.Sprintln(job.Service.Port)), bytes.NewReader(code))
	pipe, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	cmd.Stderr = os.Stderr
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	reader := bufio.NewReader(pipe)
	ready, err := reader.ReadString('\n')
	if err != nil || strings.TrimSpace(ready) != "listener-ready" {
		t.Fatalf("Linux fixture startup failed: %v", err)
	}
	var hostReady, guestReady atomic.Bool
	result, err := engine.RunWithProgress(ctx, job, Collect, func(scope string, active bool) {
		if active {
			switch scope {
			case "host":
				hostReady.Store(true)
			case "wsl":
				guestReady.Store(true)
			}
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Environments) != 2 {
		t.Fatal("comparison missing")
	}
	first, second := result.Environments[0], result.Environments[1]
	if first.Kind != "windows" || first.Routes[0].HTTP.HTTP != 204 {
		t.Fatal("incorrect Windows origin response")
	}
	if second.Kind != "wsl" || len(second.Routes) != 1 || second.Routes[0].HTTP.HTTP != 403 {
		t.Fatalf("incorrect WSL response: %+v", second)
	}
	if result.Findings[0].Environment != "wsl" || result.Findings[0].Code != "http_forbidden" {
		t.Fatal("failed to attribute the rejected request to WSL")
	}
	if !hostReady.Load() || !guestReady.Load() {
		t.Fatal("missing a real sample window notification")
	}
	t.Log("Windows and WSL both signaled that their own TCP observation windows opened.")
	io.Copy(io.Discard, reader)
	if err = cmd.Wait(); err != nil {
		t.Fatal("Linux fixture did not exit cleanly")
	}
	t.Log("Verified on real Windows + WSL 2: same address, Windows HEAD 204, WSL HEAD 403, finding attributed to WSL.")
}

// Replays the localhost boundary from microsoft/WSL#5211 under NAT.
// Both processes inherit the same proxy endpoint. No LAN listener is created.
func TestWindowsAndWSL2ProxyLoopback(t *testing.T) {
	const distro = "NetTrace-Test-Disposable"
	ctx, stop := context.WithTimeout(t.Context(), 45*time.Second)
	defer stop()
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" || !r.URL.IsAbs() {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(200)
	}))
	defer proxy.Close()
	site := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	defer site.Close()
	t.Setenv("HTTP_PROXY", proxy.URL)
	t.Setenv("WSLENV", "HTTP_PROXY/u")
	j, err := (model.Request{App: "custom", Target: site.URL, Policy: "all", Timeout: 3, Distro: distro}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	result, err := engine.Run(ctx, j, Collect)
	if err != nil {
		t.Fatal(err)
	}
	win, linux := result.Environments[0], result.Environments[1]
	if len(win.Routes) < 2 || win.Routes[1].Name != "env" || win.Routes[1].HTTP.HTTP != 200 {
		t.Fatal("host proxy control did not respond")
	}
	if len(linux.Routes) < 2 || linux.Routes[1].Name != "env" || !linux.Routes[1].Loopback {
		t.Fatalf("proxy not passed to WSL: %+v", linux)
	}
	if linux.Routes[1].TCP.Code != "proxy_refused" || linux.Routes[1].HTTP.HTTP != 0 {
		t.Fatalf("expected NAT loopback isolation, got %+v", linux.Routes[1])
	}
	if result.Findings[0].Code != "wsl_proxy_loopback" {
		t.Fatal("wrong primary finding")
	}
	t.Log("Verified G12: same loopback proxy and port. Host control received HTTP 200, WSL TCP refused before HTTP.")
}
