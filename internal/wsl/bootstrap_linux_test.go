package wsl

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nettrace/internal/model"
)

func TestLinuxBootstrap(t *testing.T) {
	if testing.Short() {
		t.Skip("builds a companion executable")
	}
	bin := filepath.Join(t.TempDir(), "nettrace-companion")
	cmd := exec.Command("go", "build", "-buildvcs=false", "-o", bin, "../../cmd/companion")
	if b, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(b))
	}
	payload, e := os.ReadFile(bin)
	if e != nil {
		t.Fatal(e)
	}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "HEAD" {
			w.WriteHeader(204)
			return
		}
		w.WriteHeader(403)
	}))
	defer s.Close()
	root := t.TempDir()
	script := strings.Replace(bootstrap, "/tmp/", root+"/", 1)
	ctx, stop := context.WithTimeout(context.Background(), 10*time.Second)
	defer stop()
	cmd = exec.CommandContext(ctx, "/bin/sh", "-c", script)
	started := false
	result, e := exchange(ctx, cmd, model.Request{App: "codex", Watch: 1, Policy: "direct", Target: s.URL, WSPath: "/socket'$()"}, payload, func() { started = true })
	if e != nil || !started || len(result.Routes) != 1 || result.Routes[0].HTTP.HTTP != 204 || result.Routes[0].WS.HTTP != 403 {
		t.Fatal(e, result)
	}
	entries, e := os.ReadDir(root)
	if e != nil || len(entries) != 0 {
		t.Fatal("probe not cleaned up")
	}
}
