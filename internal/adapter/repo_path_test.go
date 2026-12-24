package adapter

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"nettrace/internal/probe"
)

func TestSelectedRepositoryScope(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("Git unavailable")
	}
	root := t.TempDir()
	empty := filepath.Join(root, "global-config")
	if err := os.WriteFile(empty, nil, 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG_GLOBAL", empty)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	t.Setenv("GIT_CONFIG_COUNT", "0")
	t.Setenv("GIT_CONFIG_PARAMETERS", "")
	if err := os.Unsetenv("GIT_CONFIG_PARAMETERS"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_DIR", "")
	if err := os.Unsetenv("GIT_DIR"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_WORK_TREE", "")
	if err := os.Unsetenv("GIT_WORK_TREE"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_COMMON_DIR", "")
	if err := os.Unsetenv("GIT_COMMON_DIR"); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GIT_CONFIG", "")
	if err := os.Unsetenv("GIT_CONFIG"); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(root, "selected repo & 1")
	second := filepath.Join(root, "another repo")
	git := func(dir string, args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
		if b, e := cmd.CombinedOutput(); e != nil {
			t.Fatalf("git %v failed: %s", args, e.Error()+string(b))
		}
	}
	for _, dir := range []string{first, second} {
		if e := os.Mkdir(dir, 0700); e != nil {
			t.Fatal(e)
		}
		git(dir, "init", "--quiet")
	}
	git(first, "config", "--local", "http.proxy", "http://user:SECRET_PROXY@localhost:9876")
	git(second, "config", "--local", "http.proxy", "")
	git(second, "config", "--local", "http.sslVerify", "false")
	// An inherited GIT_DIR must not silently redirect the selected-repository query.
	t.Setenv("GIT_DIR", filepath.Join(second, ".git"))
	target, e := probe.ParseTarget("https://example.test")
	if e != nil {
		t.Fatal(e)
	}
	a, b := Snapshot{}, Snapshot{}
	gitWithRepo(context.Background(), target, &a, first)
	gitWithRepo(context.Background(), target, &b, second)
	if a.GitContext != "repository" || b.GitContext != "repository" {
		t.Fatalf("scope mismatch: %q %q", a.GitContext, b.GitContext)
	}
	if len(a.Candidates) != 1 || a.Candidates[0].Name != "git" || len(b.Candidates) != 0 || !strings.Contains(strings.Join(b.Notes, ","), "git_insecure") {
		t.Fatalf("did not distinguish repository configuration")
	}
	data, _ := json.Marshal(a.Facts)
	if strings.Contains(string(data), first) || strings.Contains(string(data), "SECRET_PROXY") {
		t.Fatal("raw path or credentials leaked")
	}
	invalid := Snapshot{}
	gitWithRepo(context.Background(), target, &invalid, filepath.Join(root, "missing"))
	if invalid.GitContext != "unavailable" || len(invalid.Candidates) != 0 {
		t.Fatal("invalid selection treated as inspected")
	}
	if ValidRepoPath("relative/repo") || ValidRepoPath(`\\remote\share`) || ValidRepoPath("//host/share") || ValidRepoPath("https://example.test") {
		t.Fatal("non-local absolute path accepted")
	}
}
