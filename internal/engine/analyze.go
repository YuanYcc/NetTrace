package engine

import (
	"slices"
	"strings"

	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func hasResponse(e model.Environment) bool {
	for _, r := range e.Routes {
		if r.Reached() {
			return true
		}
	}
	return false
}

// Analyze uses prioritized, explainable comparisons. Findings concern the probe or
// configuration only. Process observations never promote an HTTP or login status.
func Analyze(report model.Report) []model.Finding {
	var findings []model.Finding
	seen := make(map[[3]string]bool)
	add := func(code, level, env, route string) {
		key := [3]string{code, env, route}
		a, ok := lookup(code)
		if !ok || seen[key] {
			return
		}
		seen[key] = true
		findings = append(findings, model.Finding{Code: code, Level: level, Title: a.title, Detail: a.detail, Steps: a.steps, Guide: a.guide, Environment: env, Route: route})
	}
	hostOK, anyOK := false, false
	hostLoopbackOK := map[string]bool{}
	for _, env := range report.Environments {
		if hasResponse(env) {
			anyOK = true
			if env.Kind == "windows" {
				hostOK = true
				for _, r := range env.Routes {
					if r.Name != "direct" && r.Loopback && r.Reached() {
						hostLoopbackOK[r.Name] = true
					}
				}
			}
		}
	}
	for _, env := range report.Environments {
		kind := env.Kind
		if env.Error != "" {
			continue
		}
		direct, wsOK := false, false
		for _, r := range env.Routes {
			if r.Name == "direct" && r.Reached() {
				direct = true
			}
			if r.WS.State == probe.OK {
				wsOK = true
			}
		}
		for _, r := range env.Routes {
			if kind == "wsl" && r.Name != "direct" && (hostLoopbackOK[r.Name] || hostLoopbackOK["system"]) && r.Loopback && r.TCP.State == probe.Fail {
				add("wsl_proxy_loopback", "warning", kind, r.Name)
			}
			if direct && r.Bypassed && !r.Reached() {
				add("proxy_bypass_diff", "warning", kind, r.Name)
			}
			if wsOK && r.Reached() && r.WS.State == probe.Fail {
				add("ws_route_diff", "warning", kind, r.Name)
			}
		}
	}
	for _, env := range report.Environments {
		for _, r := range env.Routes {
			for _, s := range r.Stages() {
				if s.State == probe.Fail {
					level := "error"
					if anyOK || r.Bypassed {
						level = "warning"
					}
					add(s.Code, level, env.Kind, r.Name)
				}
			}
			if r.IPv4 == probe.OK && strings.HasPrefix(r.IPv6, "tcp_") {
				add("ipv6_failed", "warning", env.Kind, r.Name)
			}
			if r.IPv6 == probe.OK && strings.HasPrefix(r.IPv4, "tcp_") {
				add("ipv4_failed", "warning", env.Kind, r.Name)
			}
		}
	}
	for _, env := range report.Environments {
		if env.Error != "" {
			add(env.Error, "warning", env.Kind, "")
			continue
		}
		if env.Kind == "wsl" && hostOK && !hasResponse(env) {
			add("wsl_failed", "warning", env.Kind, "")
		}

		for _, r := range env.Routes {
			if r.WS.State == probe.Notice {
				add(r.WS.Code, "info", env.Kind, r.Name)
			}
			if r.HTTP.State == probe.Notice && r.HTTP.Code != "http_redirect" && r.HTTP.Code != "http_other" {
				level := "info"
				if r.HTTP.Code == "http_server" || r.HTTP.Code == "http_rate" {
					level = "warning"
				}
				add(r.HTTP.Code, level, env.Kind, r.Name)
			}
		}
	}
	// Configuration alone cannot prove why a request failed. Keep measured
	// route failures ahead of ambient configuration, and explicit HTTP
	// failures ahead of unrelated proxy settings.
	for _, env := range report.Environments {
		if strings.HasPrefix(env.Error, "wsl_") {
			continue
		}
		kind := env.Kind
		for _, ca := range env.Config.Certs {
			if ca.State == "missing" {
				add("cert_missing", "warning", kind, "")
			}
		}
		if slices.Contains(env.Config.Notes, "git_insecure") {
			add("git_insecure", "warning", kind, "")
		}
		for _, code := range env.Config.Notes {
			switch code {
			case "env_conflict", "system_env_diff":
				add(code, "info", env.Kind, "")
			}
		}
	}
	if report.Browser == "no" && anyOK {
		add("browser_diff", "info", "", "")
	}
	// A neutral redirect or unsupported anonymous HEAD should not hide
	// more specific evidence about an application.
	if len(findings) == 0 && anyOK {
		for _, env := range report.Environments {
			for _, r := range env.Routes {
				if r.HTTP.Code == "http_redirect" || r.HTTP.Code == "http_other" {
					add(r.HTTP.Code, "info", env.Kind, r.Name)
				}
			}
		}
	}
	if len(findings) == 0 {
		if anyOK {
			add("reached", "ok", "", "")
		} else {
			add("incomplete", "info", "", "")
		}
	}
	return findings
}
