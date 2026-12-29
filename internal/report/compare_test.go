package report

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func record(context, code string, ms int64) model.Report {
	return model.Report{Schema: model.Schema, Version: model.Version, Created: time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC), App: "git", LaunchContext: context, Browser: "yes", Target: "https://private-example.test", Policy: "direct", Scheme: "https", Environments: []model.Environment{{Kind: "linux", Routes: []probe.Result{{Name: "direct", DNS: probe.Stage{State: probe.OK, MS: ms}, TCP: probe.Stage{State: probe.OK, MS: ms}, Proxy: probe.Stage{State: probe.Skip}, TLS: probe.Stage{State: probe.Fail, Code: code}, HTTP: probe.Stage{State: probe.Skip}, WS: probe.Stage{State: probe.Skip}}}}}}
}

func TestCompareStableCodesNotLatency(t *testing.T) {
	a := record("standalone_terminal", "tls_untrusted", 4)
	b := record("integrated_terminal", "tls_hostname", 500)
	r, err := Compare(a, b, true)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(r.FirstProbeDifference, "TLS") {
		t.Fatalf("first difference %q", r.FirstProbeDifference)
	}
	var matched bool
	for _, row := range r.Rows {
		if strings.HasSuffix(row.Key, "/dns") && row.Different {
			t.Fatal("latency was treated as failure difference")
		}
		if strings.HasSuffix(row.Key, "/tls") {
			matched = row.Paired && row.Different && strings.Contains(row.A, "tls_untrusted") && strings.Contains(row.B, "tls_hostname")
		}
	}
	if !matched {
		t.Fatal("distinct TLS codes collapsed")
	}
	b.Environments[0].Routes[0].TLS.State = probe.Skip
	r, e := Compare(a, b, false)
	if e != nil || r.FirstProbeDifference != "" {
		t.Fatal("a skipped test was described as paired evidence")
	}
	for _, row := range r.Rows {
		if strings.HasSuffix(row.Key, "/tls") && (row.Paired || !row.Measured) {
			t.Fatal("one-sided measurement must not count as a paired test")
		}
	}
}

func TestComparisonExportPrivacyAndBoundary(t *testing.T) {
	a := record("standalone_terminal", "tls_untrusted", 4)
	b := record("integrated_terminal", "tls_hostname", 500)
	for _, format := range []string{"md", "json"} {
		body, e := RenderComparison(a, b, format, false, true)
		if e != nil || strings.Contains(body, "private-example.test") {
			t.Fatal("hidden target leaked or export failed", e)
		}
		if !strings.Contains(body, "tls_untrusted") || !strings.Contains(body, "tls_hostname") {
			t.Fatal("missing stable evidence")
		}
		if format == "md" {
			if !strings.Contains(body, "Standalone terminal") || !strings.Contains(body, "Integrated terminal") {
				t.Fatal("missing English launch labels")
			}
		} else {
			var v struct {
				Schema string
				A, B   model.Report
			}
			if e := json.Unmarshal([]byte(body), &v); e != nil || v.Schema != ComparisonSchema || v.A.Target != "" || v.B.Target != "" {
				t.Fatal("comparison schema or redaction", e)
			}
		}
		shown, e := RenderComparison(a, b, format, true, false)
		if e != nil || !strings.Contains(shown, a.Target) {
			t.Fatal("explicit target missing", e)
		}
	}
	b.Target = "https://another.test"
	if _, err := RenderComparison(a, b, "md", false, false); err == nil {
		t.Fatal("different targets admitted")
	}
	b.Target = a.Target
	b.Example = true
	if _, err := Compare(a, b, false); err == nil {
		t.Fatal("example admitted")
	}
}

func TestCompareSOCKSResolutionMode(t *testing.T) {
	a := record("standalone_terminal", "tls_untrusted", 4)
	b := record("integrated_terminal", "tls_untrusted", 9)
	for _, r := range []*model.Report{&a, &b} {
		r.Environments[0].Routes[0].Name = "env"
	}
	ar, br := &a.Environments[0].Routes[0], &b.Environments[0].Routes[0]
	ar.DNSMode = "local"
	ar.TargetDNS = &probe.Stage{State: probe.Fail, Code: "target_dns_failed"}
	br.DNSMode = "proxy"
	br.TargetDNS = &probe.Stage{State: probe.Skip, Code: "dns_via_proxy"}
	c, e := Compare(a, b, true)
	if e != nil {
		t.Fatal(e)
	}
	var mode, target bool
	for _, row := range c.Rows {
		if strings.HasSuffix(row.Key, "/dnsMode") {
			mode = row.Different && strings.Contains(row.A, "SOCKS5") && strings.Contains(row.B, "SOCKS5H")
		}
		if strings.HasSuffix(row.Key, "/targetDNS") {
			target = row.Different && strings.Contains(row.A, "target_dns_failed") && strings.Contains(row.B, "dns_via_proxy")
		}
	}
	if !mode || !target || c.FirstProbeDifference != "" {
		t.Fatal("target DNS mode/evidence lost or incorrectly paired", c)
	}
	br.DNSMode = "local"
	br.TargetDNS = &probe.Stage{State: probe.OK}
	c, e = Compare(a, b, true)
	if e != nil || !strings.HasSuffix(c.FirstProbeDifference, "Target DNS") {
		t.Fatal("missing paired DNS evidence", c, e)
	}
}

func TestConfigurationRejectionIsNotAPairedHandshake(t *testing.T) {
	a := record("desktop", "tls_failed", 0)
	b := record("desktop", "tls_failed", 0)
	for _, r := range []*model.Report{&a, &b} {
		r.Environments[0].Routes = []probe.Result{{Name: "env"}}
	}
	a.Environments[0].Routes[0].Proxy = probe.Stage{State: probe.Fail, Code: "proxy_config"}
	b.Environments[0].Routes[0].Proxy = probe.Stage{State: probe.OK, HTTP: 200}
	for _, en := range []bool{true, false} {
		result, err := Compare(a, b, en)
		if err != nil || result.FirstProbeDifference != "" {
			t.Fatalf("preflight was treated as handshake evidence: %+v, %v", result, err)
		}
		found := false
		for _, row := range result.Rows {
			if strings.HasSuffix(row.Key, "/proxy") && strings.Contains(row.A, "proxy_config") {
				found = row.Different && row.Measured && !row.Paired
			}
		}
		if !found {
			t.Fatal("a preflight error should remain visible as a one-sided difference")
		}
	}
}
