// Package adapter discovers candidate routes, not the settings of a running process.
// Implementations run locally and must never start the target application.
package adapter

import (
	"context"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/net/http/httpproxy"

	"nettrace/internal/probe"
)

type Spec struct {
	ID        string                                         `json:"id"`
	Name      string                                         `json:"name"`
	Targets   []string                                       `json:"targets"`
	Processes []string                                       `json:"-"`
	CAKeys    []string                                       `json:"-"`
	Inspect   func(context.Context, probe.Target, *Snapshot) `json:"-"`
}

var Builtins = []Spec{
	{ID: "codex", Name: "Codex", Targets: []string{"chatgpt.com", "api.openai.com", "auth.openai.com"}, Processes: []string{"codex", "codex-app-server"}, CAKeys: []string{"CODEX_CA_CERTIFICATE", "SSL_CERT_FILE", "NODE_EXTRA_CA_CERTS"}},
	{ID: "claude", Name: "Claude Code", Targets: []string{"api.anthropic.com", "claude.ai", "console.anthropic.com"}, Processes: []string{"claude"}, CAKeys: []string{"NODE_EXTRA_CA_CERTS", "SSL_CERT_FILE"}, Inspect: claude},
	{ID: "git", Name: "Git", Targets: []string{"github.com", "gitlab.com", "bitbucket.org"}, Processes: []string{"git", "git-remote-http", "git-remote-https"}, CAKeys: []string{"GIT_SSL_CAINFO", "SSL_CERT_FILE"}, Inspect: git},
	{ID: "custom", Name: "自定义", Targets: []string{}, CAKeys: []string{"SSL_CERT_FILE"}},
}

func Find(id string) (Spec, bool) {
	for _, s := range Builtins {
		if s.ID == id {
			return s, true
		}
	}
	return Spec{}, false
}

type Cert struct {
	Source string `json:"source"`
	State  string `json:"state"`
}
type Facts struct {
	Proxies    []string `json:"proxies"`
	Bypassed   []string `json:"bypassed"`
	Certs      []Cert   `json:"certs"`
	Notes      []string `json:"notes"`
	GitContext string   `json:"gitContext,omitempty"`
}

type Snapshot struct {
	Facts
	Candidates []probe.Route `json:"-"`
}

func (s *Snapshot) note(code string) {
	if !slices.Contains(s.Notes, code) {
		s.Notes = append(s.Notes, code)
	}
}

func (s *Snapshot) cert(source, path string) {
	if path == "" {
		return
	}
	state := "set"
	switch {
	case strings.HasPrefix(path, `\\`) || strings.HasPrefix(path, "//") || !filepath.IsAbs(path):
		state = "unchecked"
	default:
		f, e := os.Stat(path)
		if e != nil || !f.Mode().IsRegular() || f.Size() == 0 {
			state = "missing"
		}
	}
	s.Certs = append(s.Certs, Cert{source, state})
}

func (s *Snapshot) add(name, raw string, bypass bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return
	}
	s.Proxies = append(s.Proxies, name)
	if bypass {
		s.Bypassed = append(s.Bypassed, name)
	}
	if u, e := url.Parse(raw); strings.Contains(raw, "@") || e == nil && u.User != nil {
		s.note("credentials_omitted")
	}
	s.Candidates = append(s.Candidates, probe.Route{Name: name, Proxy: raw, Bypassed: bypass})
}

func (s Snapshot) Routes(policy string) []probe.Route {
	var out []probe.Route
	if policy != "proxy" {
		out = append(out, probe.Route{Name: "direct"})
	}
	if policy == "direct" {
		return out
	}
	for _, r := range s.Candidates {
		if r.Bypassed && policy != "all" {
			continue
		}
		out = append(out, r)
	}
	return out
}

func value(get func(string) string, key string) string {
	if x := get(strings.ToLower(key)); x != "" {
		return x
	}
	return get(key)
}

func exception(t probe.Target, raw string) bool {
	cfg := httpproxy.Config{HTTPProxy: "http://proxy.invalid", HTTPSProxy: "http://proxy.invalid", NoProxy: raw}
	u, _ := url.Parse(t.Origin())
	proxy, err := cfg.ProxyFunc()(u)
	return err == nil && proxy == nil
}

func proxyValue(get func(string) string, t probe.Target) string {
	if p := value(get, strings.ToUpper(t.Scheme)+"_PROXY"); p != "" {
		return p
	}
	return value(get, "ALL_PROXY")
}

func Inspect(ctx context.Context, spec Spec, t probe.Target) Snapshot {
	return InspectWithRepo(ctx, spec, t, "")
}

func InspectWithRepo(ctx context.Context, spec Spec, t probe.Target, repo string) Snapshot {
	s := Snapshot{Facts: Facts{Proxies: []string{}, Bypassed: []string{}, Certs: []Cert{}, Notes: []string{}}}
	s.add("env", proxyValue(os.Getenv, t), exception(t, value(os.Getenv, "NO_PROXY")))
	key := strings.ToUpper(t.Scheme) + "_PROXY"
	if a, b := os.Getenv(key), os.Getenv(strings.ToLower(key)); a != "" && b != "" && a != b {
		s.note("env_conflict")
	}
	for _, key := range spec.CAKeys {
		s.cert(key, os.Getenv(key))
	}
	if spec.ID == "git" && repo != "" {
		gitWithRepo(ctx, t, &s, repo)
	} else if spec.Inspect != nil {
		spec.Inspect(ctx, t, &s)
	}
	system(t, &s)
	if len(s.Bypassed) > 0 {
		s.note("bypass")
	}
	return s
}

func systemSettings(t probe.Target, s *Snapshot, raw, overrides string, automatic bool) {
	if automatic {
		s.note("pac")
	}
	selected := raw
	if strings.Contains(raw, "=") {
		selected = ""
		for _, part := range strings.Split(raw, ";") {
			k, v, _ := strings.Cut(strings.TrimSpace(part), "=")
			if strings.EqualFold(k, t.Scheme) {
				selected = v
				break
			}
		}
	}
	if selected == "" {
		return
	}
	bypass := false
	if ip, err := netip.ParseAddr(t.Host); err == nil && ip.IsLoopback() || t.Host == "localhost" {
		bypass = true
	}
	for _, rule := range strings.Split(strings.ToLower(overrides), ";") {
		rule = strings.TrimSpace(rule)
		if rule == "<local>" && !strings.ContainsAny(t.Host, ".:") {
			bypass = true
		}
		if match, _ := filepath.Match(rule, t.Host); match {
			bypass = true
		}
		if match, _ := filepath.Match(rule, t.Authority()); match {
			bypass = true
		}
	}
	s.add("system", selected, bypass)
	env := ""
	for _, r := range s.Candidates {
		if r.Name == "env" {
			env = r.Proxy
		}
	}
	same := false
	a, kind, e := probe.ProxyEndpoint(env)
	b, other, f := probe.ProxyEndpoint(selected)
	if e == nil && f == nil && a == b && kind == other {
		same = true
	}
	if !same {
		s.note("system_env_diff")
	}
}
