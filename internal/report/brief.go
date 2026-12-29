package report

import (
	"fmt"
	"strings"

	"nettrace/internal/model"
	"nettrace/internal/probe"
)

var briefRoutes = map[string]string{
	"direct": "Direct", "env": "Environment proxy", "system": "System proxy",
	"git": "Git proxy", "claude": "Claude proxy",
}

// brief is a short English Markdown attachment for support requests. Render
// applies Report.Share before this formatter sees the report. Only include
// structured evidence and stable codes, never free-form descriptions or logs.
func brief(r model.Report) string {
	var b strings.Builder
	line := func(format string, args ...any) { fmt.Fprintf(&b, format+"\n", args...) }
	line("# NetTrace · Support brief")
	if r.Example {
		line("\n> Simulated example. No device was tested.")
	}
	target := "hidden"
	if r.Target != "" {
		target = r.Target
	}
	line("\n- %s · NetTrace %s · %s UTC", appLabel(r.App, true), r.Version, r.Created.Format("2006-01-02 15:04"))
	line("- Target (%s) · %s", strings.ToUpper(r.Scheme), target)
	line("- Launch (self-reported) · %s · Browser access (self-reported) · %s", localizedLaunch(r.LaunchContext, true), r.Browser)
	line("- Route policy · %s · WebSocket requested · %t · Observation window · %d s", r.Policy, r.WSRequested, r.Watch)

	line("\n## Independent checks\n")
	line("| Environment | Route | Anonymous HEAD / | WebSocket | First failed step |")
	line("| --- | --- | --- | --- | --- |")
	for _, env := range r.Environments {
		if env.Error != "" || len(env.Routes) == 0 {
			reason := "No sample"
			if env.Error != "" {
				reason += " · " + env.Error
			}
			line("| %s | %s | — | — | — |", Names[env.Kind], reason)
			continue
		}
		for _, path := range env.Routes {
			label := briefRoutes[path.Name]
			if path.TargetDNS != nil && path.TargetDNS.Code == "ip_literal" {
				label += " (target is an IP literal)"
			} else if path.DNSMode != "" {
				label += " (configured target DNS mode · " + path.DNSMode + ")"
			}
			if path.Bypassed {
				label += " (bypass override)"
			}
			line("| %s | %s | %s | %s | %s |", Names[env.Kind], label,
				briefStatus(path.HTTP), briefStatus(path.WS), firstFailure(path))
		}
	}
	line("\nA response to an anonymous request does not confirm app access or login. Skipped steps are unverified.")
	line("\n## Local evidence\n")
	for _, env := range r.Environments {
		if env.Error != "" && env.Error != "no_proxy" {
			continue
		}
		details := []string{"Process observation · " + env.Observed.State}
		if env.Observed.Partial {
			details = append(details, "partial sample")
		}
		if env.Config.GitContext != "" {
			details = append(details, "Git scope · "+localizedGit(env.Config.GitContext, true))
		}
		line("- %s · %s", Names[env.Kind], strings.Join(details, " · "))
	}
	for _, finding := range r.Findings {
		place := strings.TrimSpace(Names[finding.Environment] + " " + briefRoutes[finding.Route])
		if place != "" {
			place = " · " + place
		}
		line("- %s · %s%s", finding.Level, finding.Code, place)
	}
	return b.String()
}

func briefStatus(s probe.Stage) string {
	if s.HTTP != 0 {
		return fmt.Sprintf("%d (%s)", s.HTTP, s.State)
	}
	if s.State == probe.Skip {
		return "Not tested"
	}
	return s.State
}

func firstFailure(path probe.Result) string {
	for _, step := range []struct {
		label string
		stage *probe.Stage
	}{
		{"DNS", &path.DNS}, {"Target DNS", path.TargetDNS}, {"TCP", &path.TCP},
		{"Proxy", &path.Proxy}, {"TLS", &path.TLS}, {"HTTP", &path.HTTP}, {"WebSocket", &path.WS},
	} {
		if step.stage != nil && step.stage.State == probe.Fail {
			if step.stage.Code == "proxy_config" {
				return "Proxy configuration · proxy_config"
			}
			if step.label == "Proxy" && step.stage.HTTP != 0 {
				return fmt.Sprintf("Proxy %d · %s", step.stage.HTTP, step.stage.Code)
			}
			return step.label + " · " + step.stage.Code
		}
	}
	return "—"
}
