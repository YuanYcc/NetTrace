package app

import (
	"time"

	"nettrace/internal/adapter"
	"nettrace/internal/engine"
	"nettrace/internal/model"
	"nettrace/internal/observe"
	"nettrace/internal/probe"
)

// The example is intentionally separate from Run, real history and live observations.
func example() model.Report {
	ok := func(ms int64) probe.Stage { return probe.Stage{State: "ok", MS: ms} }
	skip := probe.Stage{State: "skip"}
	route := probe.Result{Name: "direct", DNS: ok(8), TCP: ok(38), TLS: ok(52), Proxy: skip, HTTP: probe.Stage{State: "ok", MS: 84, HTTP: 200}, WS: skip}
	hostProxy := route
	hostProxy.Name = "env"
	hostProxy.Loopback = true
	hostProxy.DNS = probe.Stage{State: "skip", Code: "ip_literal"}
	hostProxy.TCP = ok(1)
	hostProxy.Proxy = probe.Stage{State: "ok", HTTP: 200, MS: 15}
	proxy := probe.Result{Name: "env", Loopback: true, DNS: hostProxy.DNS, TCP: probe.Stage{State: "fail", MS: 2, Code: "proxy_refused"}, TLS: skip, Proxy: skip, HTTP: skip, WS: skip}
	result := model.Report{Schema: model.Schema, Version: model.Version, Created: time.Date(2026, 1, 1, 8, 0, 0, 0, time.UTC), App: "codex", Target: "https://api.example.com", Scheme: "https", Browser: "yes", Policy: "compare", Watch: 8, Duration: 8140, Example: true,
		Environments: []model.Environment{
			{Kind: "windows", Routes: []probe.Result{route, hostProxy}, Config: adapter.Facts{Proxies: []string{"env"}}, Observed: observe.Result{State: "observed", Processes: 1, Matches: []observe.Match{{Scope: "proxy", State: "established"}}}},
			{Kind: "wsl", Routes: []probe.Result{route, proxy}, Config: adapter.Facts{Proxies: []string{"env"}}, Observed: observe.Result{State: "no_match", Processes: 1, Matches: []observe.Match{}}},
		},
	}
	result.Findings = engine.Analyze(result)
	return result
}
