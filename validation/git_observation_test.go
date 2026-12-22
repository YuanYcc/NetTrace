//go:build linux || windows

package validation

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"nettrace/internal/engine"
	"nettrace/internal/model"
	"nettrace/internal/observe"
)

// The probe reaches the website. The real Git client reaches that same peer but
// cannot read the repository. Neither success is evidence of a working Git login.
func TestGitRequestFailsWhileProbeAndTCPPass(t *testing.T) {
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("Git is needed for an application-level observation")
	}
	ctx, stop := context.WithTimeout(t.Context(), 15*time.Second)
	defer stop()
	started, release := make(chan struct{}, 1), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == "HEAD" && r.URL.Path == "/":
			w.WriteHeader(200)
		case r.Method == "GET" && r.URL.Path == "/private.git/info/refs":
			select {
			case started <- struct{}{}:
			default:
			}
			select {
			case <-ctx.Done():
			case <-release:
			}
			w.WriteHeader(403)
		default:
			w.WriteHeader(404)
		}
	}))
	defer server.Close()
	t.Chdir(t.TempDir())
	cmd := exec.CommandContext(ctx, git, "-c", "http.proxy=", "-c", "credential.helper=", "ls-remote", server.URL+"/private.git")
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1", "GIT_TERMINAL_PROMPT=0", "GIT_CONFIG_COUNT=0", "GIT_TRACE=0", "GIT_TRACE_CURL=0", "LC_ALL=C")
	var messages strings.Builder
	cmd.Stderr = &messages
	must(t, cmd.Start())
	select {
	case <-started:
	case <-ctx.Done():
		cmd.Wait()
		t.Fatal("Git did not contact the isolated fixture")
	}
	j, err := (model.Request{App: "git", Target: server.URL, Watch: 1, Policy: "direct"}).Validate()
	must(t, err)
	report, err := engine.Run(ctx, j, nil)
	close(release)
	gitErr := cmd.Wait()
	must(t, err)
	if gitErr == nil || !strings.Contains(messages.String(), "403") {
		t.Fatal("expected Git to reject HTTP 403")
	}
	e := report.Environments[0]
	if e.Routes[0].HTTP.HTTP != 200 || !slices.Contains(e.Observed.Matches, observe.Match{Scope: "target", State: "established"}) {
		t.Fatalf("missing independent evidence: %+v", e.Observed)
	}
	if strings.Contains(report.Findings[0].Title, "应用正常") {
		t.Fatal("misleading success")
	}
	t.Log("Observed real Git TCP connection; independent HEAD 200, actual git ls-remote denied with HTTP 403.")
}
