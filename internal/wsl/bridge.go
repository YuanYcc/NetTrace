// Package wsl is the only Windows-to-Linux boundary. The companion receives a
// validated origin, never the original URL, credentials, or host configuration.
package wsl

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"

	"nettrace/internal/engine"
	"nettrace/internal/model"
	"nettrace/internal/probe"
)

// Neither the distro name nor the target is interpolated in this fixed shell program.
// POSIX read consumes one JSON line. The remainder is the embedded Linux executable.
const bootstrap = `set -eu
umask 077
IFS= read -r request
dir=$(mktemp -d /tmp/nettrace.XXXXXXXX)
trap 'rm -f "$dir/probe"; rmdir "$dir"' EXIT
trap 'exit 1' HUP INT TERM
cat > "$dir/probe"
chmod 700 "$dir/probe"
printf '%s\n' "$request" | "$dir/probe"`

var (
	errLaunch   = errors.New("wsl_launch_failed")
	errResponse = errors.New("wsl_response_invalid")
)

func Collect(ctx context.Context, j model.Job, ready engine.Window) model.Environment {
	return collect(ctx, j, ready, companion, Distributions, command)
}

// Keep host errors local and expose only known codes. No distro output or names.
func collect(ctx context.Context, j model.Job, ready engine.Window, program []byte, distributions func() []string, launch func(context.Context, string) *exec.Cmd) model.Environment {
	fail := func(code string) model.Environment {
		return model.Environment{Kind: "wsl", Error: code}
	}
	if len(program) == 0 {
		return fail("wsl_bundle_missing")
	}
	if !slices.Contains(distributions(), j.Distro) {
		return fail("wsl_distro_unavailable")
	}
	dur := time.Duration(18+j.Timeout*3+j.Watch) * time.Second
	ctx, stop := context.WithTimeout(ctx, dur)
	defer stop()
	cmd := launch(ctx, j.Distro)
	if cmd == nil {
		return fail("wsl_launch_failed")
	}
	e, err := exchange(ctx, cmd, j.Request, program, ready)
	if err != nil {
		switch {
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			return fail("wsl_timeout")
		case errors.Is(err, errLaunch):
			return fail("wsl_launch_failed")
		default:
			return fail("wsl_response_invalid")
		}
	}
	return e
}

func exchange(ctx context.Context, cmd *exec.Cmd, r model.Request, program []byte, ready engine.Window) (model.Environment, error) {
	var empty model.Environment
	r.Distro = ""
	r.RepoPath = "" // host repository selection must not cross the boundary
	r.Browser = "unknown"
	line, err := json.Marshal(r)
	if err != nil {
		return empty, errResponse
	}
	cmd.Stdin = io.MultiReader(bytes.NewReader(append(line, '\n')), bytes.NewReader(program))
	cmd.WaitDelay = 2 * time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return empty, errLaunch
	}
	if err = cmd.Start(); err != nil {
		stdout.Close()
		return empty, errLaunch
	}
	// A descendant may hold the stdout pipe open after wsl.exe exits.
	// Don't let that defeat the collection deadline.
	closeOnCancel := context.AfterFunc(ctx, func() { stdout.Close() })
	defer closeOnCancel()
	reader := bufio.NewReader(io.LimitReader(stdout, 65537))
	// Optional, fixed control line. No application or network data is forwarded.
	if line, err := reader.Peek(len("OBSERVE\n")); err == nil && string(line) == "OBSERVE\n" {
		reader.Discard(len(line))
		if r.Watch > 0 && ready != nil {
			ready()
		}
	}
	data, err := io.ReadAll(reader)
	stdout.Close()
	waitErr := cmd.Wait()
	if err != nil || len(data) > 65536 {
		return empty, errResponse
	}
	if waitErr != nil {
		return empty, errLaunch
	}
	var result model.Environment
	if json.Unmarshal(data, &result) != nil || !valid(result) {
		return empty, errResponse
	}
	return result, nil
}

func member(word, set string) bool { return slices.Contains(strings.Fields(set), word) }

// A distro is a separate trust boundary. Do not allow arbitrary strings, control
// sequences, address data or file paths to enter UI, Markdown or JSON reports.
func valid(e model.Environment) bool {
	if e.Kind != "wsl" || (e.Error != "" && e.Error != "no_proxy") || len(e.Routes) > 4 || len(e.Routes) == 0 && e.Error == "" {
		return false
	}
	for _, r := range e.Routes {
		if !member(r.Name, "direct env git claude") {
			return false
		}
		// Target DNS fields are optional in v1 reports; never trust
		// arbitrary strings from the distro.
		switch r.DNSMode {
		case "":
			if r.TargetDNS != nil {
				return false
			}
		case "local", "proxy":
			if r.Name == "direct" || r.TargetDNS == nil {
				return false
			}
			s := r.TargetDNS
			if s.HTTP != 0 || !member(s.State, "ok fail skip") {
				return false
			}
			if r.DNSMode == "proxy" && (s.State != probe.Skip || !member(s.Code, "dns_via_proxy ip_literal")) {
				return false
			}
			if r.DNSMode == "local" {
				switch s.State {
				case probe.OK:
					if s.Code != "" {
						return false
					}
				case probe.Fail:
					if !member(s.Code, "target_dns_failed target_dns_timeout") {
						return false
					}
				case probe.Skip:
					if s.Code != "" && s.Code != "ip_literal" {
						return false
					}
				}
			}
		default:
			return false
		}
		for _, s := range r.Stages() {
			if !member(s.State, "ok fail skip notice") || s.MS < 0 || s.MS > 180000 || s.HTTP < 0 || s.HTTP > 599 {
				return false
			}
			if s.Code != "" && engine.Label(s.Code) == "" {
				return false
			}
		}
		for _, f := range []string{r.IPv4, r.IPv6} {
			if f != "" && !member(f, "ok skip tcp_refused tcp_failed tcp_timeout") {
				return false
			}
		}
	}
	o := e.Observed
	if !member(o.State, "observed no_match not_running unavailable cancelled disabled") || o.Processes < 0 || o.Processes > 100000 || len(o.Matches) > 6 {
		return false
	}
	for _, m := range o.Matches {
		if !member(m.Scope, "target proxy") || !member(m.State, "established connecting other") {
			return false
		}
	}
	c := e.Config
	// Only guest startup-directory inspection is possible: never claim
	// that the Windows-selected repository was collected inside WSL.
	if c.GitContext != "" && !member(c.GitContext, "process unavailable") {
		return false
	}
	if len(c.Certs) > 8 || len(c.Notes) > 16 || len(c.Proxies) > 3 || len(c.Bypassed) > 3 {
		return false
	}
	for _, x := range c.Certs {
		if !member(x.Source, "CODEX_CA_CERTIFICATE SSL_CERT_FILE NODE_EXTRA_CA_CERTS GIT_SSL_CAINFO http.sslCAInfo settings.NODE_EXTRA_CA_CERTS settings.SSL_CERT_FILE") || !member(x.State, "set missing unchecked") {
			return false
		}
	}
	for _, x := range c.Notes {
		if !member(x, "credentials_omitted env_conflict bypass git_proxy_off git_insecure git_missing git_unreadable claude_unreadable") {
			return false
		}
	}
	for _, xs := range [][]string{c.Proxies, c.Bypassed} {
		for _, x := range xs {
			if !member(x, "env git claude") {
				return false
			}
		}
	}
	return true
}

// Serve is called by the Linux-only companion. Do not recursively launch WSL.
func Serve(ctx context.Context, in io.Reader, out io.Writer) error {
	var r model.Request
	if json.NewDecoder(io.LimitReader(in, 4096)).Decode(&r) != nil || r.Distro != "" || r.RepoPath != "" {
		return errors.New("bad request")
	}
	j, e := r.Validate()
	if e != nil || j.Target != r.Target || probe.CheckWSPath(r.WSPath) != nil {
		return errors.New("bad origin")
	}
	result := engine.Local(ctx, j, func() { io.WriteString(out, "OBSERVE\n") })
	result.Kind = "wsl"
	return json.NewEncoder(out).Encode(result)
}
