package adapter

import (
	"context"
	"encoding/json"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"nettrace/internal/probe"
)

func claude(_ context.Context, t probe.Target, s *Snapshot) {
	dir := os.Getenv("CLAUDE_CONFIG_DIR")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return
		}
		dir = filepath.Join(home, ".claude")
	}
	if strings.HasPrefix(dir, `\\`) || strings.HasPrefix(dir, "//") {
		s.note("claude_unreadable")
		return
	}
	path := filepath.Join(dir, "settings.json")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return
	}
	if err != nil || !info.Mode().IsRegular() || info.Size() > 1<<20 {
		s.note("claude_unreadable")
		return
	}
	f, err := os.Open(path)
	if err != nil {
		s.note("claude_unreadable")
		return
	}
	defer f.Close()
	var conf struct {
		Env map[string]json.RawMessage `json:"env"`
	}
	if json.NewDecoder(io.LimitReader(f, 1<<20)).Decode(&conf) != nil {
		s.note("claude_unreadable")
		return
	}
	// Intentionally only read network keys. Never copy arbitrary settings into the result.
	get := func(key string) string {
		var value string
		if v, ok := conf.Env[key]; ok {
			_ = json.Unmarshal(v, &value)
		}
		return value
	}
	except := value(get, "NO_PROXY")
	if except == "" {
		except = value(os.Getenv, "NO_PROXY")
	}
	s.add("claude", proxyValue(get, t), exception(t, except))
	s.cert("settings.NODE_EXTRA_CA_CERTS", get("NODE_EXTRA_CA_CERTS"))
	s.cert("settings.SSL_CERT_FILE", get("SSL_CERT_FILE"))
}

func git(ctx context.Context, t probe.Target, s *Snapshot) {
	gitWithRepo(ctx, t, s, "")
}

func gitWithRepo(ctx context.Context, t probe.Target, s *Snapshot, repo string) {
	s.GitContext = "unavailable"
	bin, e := exec.LookPath("git")
	if e != nil {
		s.note("git_missing")
		return
	}
	ctx, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	args := []string{}
	var env []string
	if repo != "" {
		if !ValidRepoPath(repo) {
			return
		}
		local, err := filepath.EvalSymlinks(repo)
		if err != nil || !ValidRepoPath(local) {
			return
		}
		info, err := os.Stat(local)
		if err != nil || !info.IsDir() {
			return
		}
		args = []string{"-C", local}
		// Do not let location overrides inherited from NetTrace make us claim
		// that an explicitly selected repository was inspected when it was not.
		for _, entry := range os.Environ() {
			key, _, _ := strings.Cut(entry, "=")
			switch strings.ToUpper(key) {
			case "GIT_DIR", "GIT_COMMON_DIR", "GIT_WORK_TREE", "GIT_CONFIG":
				continue
			}
			env = append(env, entry)
		}
	}
	command := func(arguments ...string) *exec.Cmd {
		cmd := exec.CommandContext(ctx, bin, append(append([]string{}, args...), arguments...)...)
		cmd.Env = env
		return cmd
	}
	if repo != "" {
		// Verify that this directory is inside a real worktree or a bare repo.
		// No repository paths, stdout errors, or arbitrary settings are retained.
		cmd := command("rev-parse", "--is-inside-work-tree", "--is-bare-repository")
		hide(cmd)
		data, err := cmd.Output()
		status := strings.Fields(string(data))
		if err != nil || len(status) != 2 || (status[0] != "true" && status[1] != "true") {
			return
		}
		s.GitContext = "repository"
	} else {
		s.GitContext = "process"
	}
	read := func(key string) (string, bool) {
		cmd := command("config", "--get-urlmatch", key, t.Origin()+"/")
		hide(cmd)
		pipe, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			s.note("git_unreadable")
			s.GitContext = "unavailable"
			return "", false
		}
		data, err := io.ReadAll(io.LimitReader(pipe, 8193))
		pipe.Close()
		if e := cmd.Wait(); e != nil || err != nil || len(data) > 8192 {
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || err != nil || len(data) > 8192 {
				s.note("git_unreadable")
				s.GitContext = "unavailable"
			}
			return "", false
		}
		return strings.TrimSpace(string(data)), true
	}
	if p, ok := read("http.proxy"); ok {
		if p == "" {
			s.note("git_proxy_off")
		} else {
			s.add("git", p, exception(t, value(os.Getenv, "NO_PROXY")))
		}
	}
	if ca, ok := read("http.sslCAInfo"); ok {
		s.cert("http.sslCAInfo", ca)
	}
	if verify, ok := read("http.sslVerify"); ok && gitFalse(verify) || os.Getenv("GIT_SSL_NO_VERIFY") != "" {
		s.note("git_insecure")
	}
}

func gitFalse(s string) bool {
	switch strings.ToLower(s) {
	case "false", "0", "off", "no", "":
		return true
	}
	return false
}
