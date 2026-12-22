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
	bin, e := exec.LookPath("git")
	if e != nil {
		s.note("git_missing")
		return
	}
	ctx, stop := context.WithTimeout(ctx, 3*time.Second)
	defer stop()
	read := func(key string) (string, bool) {
		cmd := exec.CommandContext(ctx, bin, "config", "--get-urlmatch", key, t.Origin()+"/")
		hide(cmd)
		pipe, err := cmd.StdoutPipe()
		if err != nil || cmd.Start() != nil {
			s.note("git_unreadable")
			return "", false
		}
		data, err := io.ReadAll(io.LimitReader(pipe, 8193))
		pipe.Close()
		if e := cmd.Wait(); e != nil || err != nil || len(data) > 8192 {
			if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || err != nil || len(data) > 8192 {
				s.note("git_unreadable")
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
