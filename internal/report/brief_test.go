package report

import (
	"strings"
	"testing"

	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func TestSupportBrief(t *testing.T) {
	r := record("integrated_terminal", "tls_hostname", 10)
	r.Example = true
	r.Findings = []model.Finding{{Code: "tls_hostname", Level: "error", Title: "private wording", Detail: "private wording"}}
	host := &r.Environments[0]
	host.Observed.State = "no_match"
	host.Observed.Partial = true
	host.Config.GitContext = "repository"
	host.Routes = append(host.Routes, probe.Result{Name: "env", DNSMode: "local",
		TargetDNS: &probe.Stage{State: probe.Fail, Code: "target_dns_timeout"}, TCP: probe.Stage{State: probe.OK},
		HTTP: probe.Stage{State: probe.Skip}, WS: probe.Stage{State: probe.Skip}},
		probe.Result{Name: "system", HTTP: probe.Stage{State: probe.Notice, HTTP: 403}, WS: probe.Stage{State: probe.Fail, HTTP: 404, Code: "ws_path"}})
	r.Environments = append(r.Environments, model.Environment{Kind: "wsl", Error: "wsl_timeout"})
	for _, reveal := range []bool{false, true} {
		body, err := Render(r, "brief", reveal)
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{"Simulated example", "Integrated terminal", "01:02 UTC", "TLS · tls_hostname", "Target DNS · target_dns_timeout", "WSL | No sample", "wsl_timeout", "no_match", "partial sample", "Selected repository", "403 (notice)", "404 (fail)", "Not tested"} {
			if !strings.Contains(body, want) {
				t.Fatalf("missing %q in %s", want, body)
			}
		}
		if strings.Contains(body, r.Target) != reveal || strings.Contains(body, "private wording") || strings.Contains(body, "01:02:03") {
			t.Fatal("brief does not respect the sharing boundary")
		}
	}
}

func TestBriefProxyAuthenticationDoesNotCountAsTargetResponse(t *testing.T) {
	r := record("desktop", "tls_failed", 10)
	r.Environments[0].Routes = []probe.Result{{Name: "system", DNS: probe.Stage{State: probe.Skip, Code: "ip_literal"}, TCP: probe.Stage{State: probe.OK},
		Proxy: probe.Stage{State: probe.Fail, HTTP: 407, Code: "proxy_auth"}, HTTP: probe.Stage{State: probe.Skip}, WS: probe.Stage{State: probe.Skip}}}
	body, err := Render(r, "brief", false)
	if err != nil || !strings.Contains(body, "System proxy | Not tested | Not tested | Proxy 407 · proxy_auth") {
		t.Fatal("unexpected proxy authentication summary", err, body)
	}
}

func TestBriefDistinguishesDNSModeFromEvidence(t *testing.T) {
	r := record("desktop", "tls_failed", 0)
	path := &r.Environments[0].Routes[0]
	path.Name = "env"
	for _, mode := range []string{"local", "proxy"} {
		path.DNSMode = mode
		path.TargetDNS = &probe.Stage{State: probe.Skip, Code: "ip_literal"}
		body, err := Render(r, "brief", false)
		if err != nil || !strings.Contains(body, "target is an IP literal") || strings.Contains(body, "target DNS mode") {
			t.Fatal("IP literal was described as a DNS lookup", err, body)
		}
		path.TargetDNS = &probe.Stage{State: probe.Skip}
		body, err = Render(r, "brief", false)
		if err != nil || !strings.Contains(body, "configured target DNS mode · "+mode) {
			t.Fatal("missing configured DNS mode", err, body)
		}
	}
}
