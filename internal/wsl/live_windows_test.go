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
	job, err := (model.Request{App: "custom", Target: service.URL, Policy: "direct", Timeout: 3, Distro: distro}).Validate()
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
	result, err := engine.Run(ctx, job, Collect)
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
	io.Copy(io.Discard, reader)
	if err = cmd.Wait(); err != nil {
		t.Fatal("Linux fixture did not exit cleanly")
	}
	t.Log("Verified on real Windows + WSL 2: same address, Windows HEAD 204, WSL HEAD 403, finding attributed to WSL.")
}
