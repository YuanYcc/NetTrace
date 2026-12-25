package engine

import (
	"nettrace/internal/model"
	"nettrace/internal/probe"
	"testing"
)

func TestWSLProxyLoopbackRequiresComparableHostProxy(t *testing.T) {
	direct := probe.Result{Name: "direct", HTTP: probe.Stage{State: probe.OK, HTTP: 200}}
	wsl := probe.Result{Name: "env", Loopback: true, TCP: probe.Stage{State: probe.Fail, Code: "proxy_refused"}}
	for _, tc := range []struct {
		name string
		host probe.Result
		want bool
	}{
		{"both proxies failed", probe.Result{Name: "env", Loopback: true, TCP: probe.Stage{State: probe.Fail, Code: "proxy_refused"}}, false},
		{"windows system loopback proxy succeeds", probe.Result{Name: "system", Loopback: true, HTTP: direct.HTTP}, true},
		{"different non-system config source", probe.Result{Name: "git", Loopback: true, HTTP: direct.HTTP}, false},
		{"non-loopback host", probe.Result{Name: "env", HTTP: direct.HTTP}, false},
		{"comparable path succeeds", probe.Result{Name: "env", Loopback: true, HTTP: direct.HTTP}, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := model.Report{Environments: []model.Environment{{Kind: "windows", Routes: []probe.Result{direct, tc.host}}, {Kind: "wsl", Routes: []probe.Result{wsl}}}}
			f := Analyze(r)
			comparison, observed := false, false
			for _, find := range f {
				comparison = comparison || find.Code == "wsl_proxy_loopback"
				observed = observed || (find.Code == "proxy_refused" && find.Environment == "wsl")
			}
			if comparison != tc.want || !observed {
				t.Fatalf("unexpected attribution: %+v", f)
			}
		})
	}
}

func TestIPv6TimeoutTriggersFinding(t *testing.T) {
	r := model.Report{
		Environments: []model.Environment{{
			Kind: "windows",
			Routes: []probe.Result{{
				Name: "direct",
				IPv4: probe.OK,
				IPv6: "tcp_timeout",
				HTTP: probe.Stage{State: probe.OK, HTTP: 200},
			}},
		}},
	}
	for _, find := range Analyze(r) {
		if find.Code == "ipv6_failed" {
			return
		}
	}
	t.Fatalf("expected ipv6_failed finding for IPv6 tcp_timeout")
}
