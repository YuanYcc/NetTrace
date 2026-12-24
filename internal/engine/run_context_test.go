package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"nettrace/internal/adapter"
	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func TestRepoPathNotForwardedOrReported(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	defer srv.Close()
	repo := t.TempDir()
	job, err := (model.Request{App: "git", Target: srv.URL, Timeout: 2, Policy: "direct", Distro: "fixture", RepoPath: repo, LaunchContext: "extension"}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	called := make(chan string, 1)
	result, err := Run(context.Background(), job, func(_ context.Context, remote model.Job, _ Window) model.Environment {
		called <- remote.RepoPath
		return model.Environment{Kind: "wsl", Error: "wsl_unavailable"}
	})
	if err != nil {
		t.Fatal(err)
	}
	if path := <-called; path != "" {
		t.Fatal("host path forwarded to WSL")
	}
	encoded, e := json.Marshal(result)
	if e != nil || strings.Contains(string(encoded), repo) || strings.Contains(string(encoded), "repoPath") {
		t.Fatal("host path retained in report")
	}
	if result.LaunchContext != "extension" {
		t.Fatal("missing self-reported launch context")
	}
}

func TestProxyOnlyWithoutApprovedProxyNeverConnectsDirect(t *testing.T) {
	var n atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { n.Add(1); w.WriteHeader(http.StatusNoContent) }))
	defer srv.Close()
	job, err := (model.Request{App: "custom", Target: srv.URL, Timeout: 1, Policy: "proxy"}).Validate()
	if err != nil {
		t.Fatal(err)
	}
	result := RunRoutes(context.Background(), job, "linux", adapter.Snapshot{}, probe.Client{})
	if result.Error != "no_proxy" || len(result.Routes) != 0 || n.Load() != 0 {
		t.Fatal("proxy-only fell back to a direct HTTP request")
	}
}
