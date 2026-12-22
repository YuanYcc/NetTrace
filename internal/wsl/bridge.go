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

func Collect(ctx context.Context, j model.Job, ready engine.Window) model.Environment {
	fail := model.Environment{Kind: "wsl", Error: "wsl_unavailable"}
	if len(companion) == 0 || !slices.Contains(Distributions(), j.Distro) {
		return fail
	}
	dur := time.Duration(18+j.Timeout*3+j.Watch) * time.Second
	ctx, stop := context.WithTimeout(ctx, dur)
	defer stop()
	cmd := command(ctx, j.Distro)
	if cmd == nil {
		return fail
	}
	e, err := exchange(cmd, j.Request, companion, ready)
	if err != nil {
		return fail
	}
	return e
}

func exchange(cmd *exec.Cmd, r model.Request, program []byte, ready engine.Window) (model.Environment, error) {
	var empty model.Environment
	r.Distro = ""
	r.Browser = "unknown"
	line, err := json.Marshal(r)
	if err != nil {
		return empty, err
	}
	cmd.Stdin = io.MultiReader(bytes.NewReader(append(line, '\n')), bytes.NewReader(program))
	cmd.WaitDelay = 2 * time.Second
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return empty, err
	}
	if err = cmd.Start(); err != nil {
		return empty, err
	}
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
	if err != nil || waitErr != nil || len(data) > 65536 {
		return empty, errors.New("WSL companion failed")
	}
	var result model.Environment
	if json.Unmarshal(data, &result) != nil || !valid(result) {
		return empty, errors.New("invalid WSL response")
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
	if json.NewDecoder(io.LimitReader(in, 4096)).Decode(&r) != nil || r.Distro != "" {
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
