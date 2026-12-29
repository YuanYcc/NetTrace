package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"

	"nettrace/internal/model"
	"nettrace/internal/probe"
)

// Comparison is made only between two real records for the same normalized origin.
// Labels contain fixed vocabulary; the stage state, code and HTTP status are compared
// without latency, raw network configuration or app-authentication assumptions.
const ComparisonSchema = "nettrace.comparison/v1"

type ComparisonRow struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	A         string `json:"a"`
	B         string `json:"b"`
	Different bool   `json:"different"`
	Measured  bool   `json:"measured"`
	Paired    bool   `json:"paired"` // Both measured this probe step.
}
type Comparison struct {
	Rows                 []ComparisonRow `json:"rows"`
	FirstProbeDifference string          `json:"firstProbeDifference,omitempty"`
	NextCheck            string          `json:"nextCheck,omitempty"`
}
type fact struct {
	key, label, value string
	measured          bool
	stage             string
}

func lang(en bool, zh, english string) string {
	if en {
		return english
	}
	return zh
}
func launchLabel(s string) string { return localizedLaunch(s, false) }
func localizedLaunch(s string, en bool) string {
	switch s {
	case "standalone_terminal":
		return lang(en, "独立终端", "Standalone terminal")
	case "integrated_terminal":
		return lang(en, "集成终端", "Integrated terminal")
	case "desktop":
		return lang(en, "桌面应用", "Desktop application")
	case "extension":
		return lang(en, "编辑器扩展", "Editor extension")
	case "other":
		return lang(en, "其他", "Other")
	default:
		return lang(en, "未说明", "Not specified")
	}
}
func gitLabel(s string) string { return localizedGit(s, false) }
func localizedGit(s string, en bool) string {
	switch s {
	case "repository":
		return lang(en, "所选仓库", "Selected repository")
	case "process":
		return lang(en, "NetTrace 启动目录", "NetTrace working directory")
	case "unavailable":
		return lang(en, "未能确认配置范围", "Configuration scope unavailable")
	default:
		return lang(en, "无记录", "Not recorded")
	}
}
func appLabel(id string, en bool) string {
	switch id {
	case "codex":
		return "Codex"
	case "claude":
		return "Claude Code"
	case "git":
		return "Git"
	default:
		return lang(en, "自定义", "Custom")
	}
}
func valueLabel(id string, en bool) string {
	if en {
		return id
	}
	if id == "direct-mode" {
		return "仅直连"
	}
	if n := Names[id]; n != "" {
		return n
	}
	return id
}
func uniqueSorted(s []string) []string {
	s = slices.Clone(s)
	slices.Sort(s)
	return slices.Compact(s)
}
func facts(r model.Report, en bool) []fact {
	out := []fact{}
	add := func(k, label, value string) { out = append(out, fact{key: k, label: label, value: value}) }
	asList := func(s []string) string {
		if len(s) == 0 {
			return lang(en, "无", "None")
		}
		return strings.Join(uniqueSorted(s), ", ")
	}
	add("browser", lang(en, "浏览器反馈（自述）", "Browser (self-report)"), valueLabel(r.Browser, en))
	add("launch", lang(en, "应用启动方式（自述）", "App launch (self-report)"), localizedLaunch(r.LaunchContext, en))
	policy := r.Policy
	if policy == "direct" {
		policy = "direct-mode"
	}
	add("policy", lang(en, "所选路径", "Route policy"), func() string {
		if en && policy == "direct-mode" {
			return "direct"
		}
		return valueLabel(policy, en)
	}())
	add("watch", lang(en, "观测窗口（秒）", "Observation window (s)"), fmt.Sprint(r.Watch))
	add("wsRequested", lang(en, "WebSocket 是否选测", "WebSocket requested"), fmt.Sprint(r.WSRequested))
	for _, e := range r.Environments {
		prefix := e.Kind + "/"
		location := valueLabel(e.Kind, en) + " · "
		if e.Error != "" {
			add(prefix+"error", location+lang(en, "环境", "Environment"), e.Error)
		}
		if e.Error == "" || e.Error == "no_proxy" {
			add(prefix+"proxy", location+lang(en, "配置的代理来源", "Proxy sources"), asList(e.Config.Proxies))
			add(prefix+"bypassed", location+lang(en, "代理例外", "Proxy bypass"), asList(e.Config.Bypassed))
			add(prefix+"notes", location+lang(en, "配置线索", "Configuration notes"), asList(e.Config.Notes))
			if e.Config.GitContext != "" {
				add(prefix+"gitContext", location+lang(en, "Git 配置范围", "Git configuration scope"), localizedGit(e.Config.GitContext, en))
			}
			for _, c := range e.Config.Certs {
				add(prefix+"cert/"+c.Source, location+"CA "+c.Source, c.State)
			}
		}
		for _, route := range e.Routes {
			key := prefix + "route/" + route.Name + "/"
			label := location + valueLabel(route.Name, en) + " · "
			add(key+"bypass", label+lang(en, "例外对照", "Bypass override"), fmt.Sprint(route.Bypassed))
			type stageFact struct {
				k, label string
				s        probe.Stage
			}
			dnsLabel := "DNS"
			fields := []stageFact{}
			if route.TargetDNS != nil {
				dnsLabel = lang(en, "代理地址 DNS", "Proxy endpoint DNS")
				mode := lang(en, "本地（SOCKS5）", "Local (SOCKS5)")
				if route.DNSMode == "proxy" {
					mode = lang(en, "代理端（SOCKS5H）", "Proxy-side (SOCKS5H)")
				}
				add(key+"dnsMode", label+lang(en, "目标 DNS 解析方式", "Target DNS mode"), mode)
			}
			fields = append(fields, stageFact{"dns", dnsLabel, route.DNS})
			if route.TargetDNS != nil {
				fields = append(fields, stageFact{"targetDNS", lang(en, "目标 DNS", "Target DNS"), *route.TargetDNS})
			}
			fields = append(fields, stageFact{"tcp", "TCP", route.TCP}, stageFact{"proxy", lang(en, "代理握手", "Proxy handshake"), route.Proxy}, stageFact{"tls", "TLS", route.TLS}, stageFact{"http", "HTTP", route.HTTP}, stageFact{"ws", "WebSocket", route.WS})
			for _, field := range fields {
				// Use the actual stable code. TLS hostname mismatch and bad CA
				// must never collapse to one generic "TLS failed" label.
				s := field.s
				v := valueLabel(s.State, en)
				if s.Code != "" {
					v += " · " + s.Code
				}
				if s.HTTP != 0 {
					v += fmt.Sprintf(" · %d", s.HTTP)
				}
				// A preflight configuration rejection made no handshake attempt.
				measured := s.Code != "proxy_config" && (s.State == probe.OK || s.State == probe.Fail || s.State == probe.Notice)
				out = append(out, fact{key: key + field.k, label: label + field.label, value: v, measured: measured, stage: field.k})
			}
			if route.IPv4 != "" || route.IPv6 != "" {
				add(key+"ipv4", label+"IPv4", route.IPv4)
				add(key+"ipv6", label+"IPv6", route.IPv6)
			}
		}
		if e.Error == "" {
			matches := []string{}
			for _, m := range e.Observed.Matches {
				matches = append(matches, m.Scope+" TCP "+m.State)
			}
			add(prefix+"observe", location+lang(en, "进程观测", "Process observation"), valueLabel(e.Observed.State, en)+fmt.Sprintf(" · %s · partial=%t", asList(matches), e.Observed.Partial))
		}
	}
	for _, f := range r.Findings {
		// Findings are already deduplicated by engine (code/environment/route).
		k := strings.Join([]string{"finding", f.Code, f.Environment, f.Route}, "/")
		add(k, lang(en, "线索 ", "Finding ")+f.Code+" "+strings.TrimSpace(f.Environment+" "+f.Route), f.Level)
	}
	return out
}

func nextCheck(stage string, en bool) string {
	switch stage {
	case "dns", "targetDNS":
		return lang(en, "对照两种启动方式的 DNS 设置和解析结果。", "Compare DNS settings and resolution in the two launch contexts.")
	case "tcp":
		return lang(en, "核对两次是否连接同一方向、端口以及代理类型。", "Verify endpoint direction, port and proxy type in both runs.")
	case "proxy":
		return lang(en, "核对适用代理配置和代理握手要求。", "Compare applicable proxy settings and handshake requirements.")
	case "tls":
		return lang(en, "核对各环境的证书信任、主机名及系统时间；不要关闭 TLS 验证。", "Compare trust configuration, hostname and system time; keep TLS verification enabled.")
	case "http":
		return lang(en, "核对同一服务的匿名响应状态；在原应用单独复现。", "Compare anonymous response status and reproduce separately in the original application.")
	case "ws":
		return lang(en, "确认两次选择的是相同公开 WebSocket 路径，然后单独复现。", "Confirm the same public WebSocket path was selected and reproduce separately.")
	default:
		return lang(en, "先统一所选路径、网络环境、观测选项并重试原应用。", "Match route policy, network and observation settings, then retry the original app.")
	}
}

func Compare(a, b model.Report, en bool) (Comparison, error) {
	if a.Example || b.Example || a.Target == "" || a.Target != b.Target {
		return Comparison{}, errors.New("只有同一服务的两份实际诊断记录才能对照")
	}
	left, right := facts(a, en), facts(b, en)
	l := map[string]fact{}
	r := map[string]fact{}
	keys := []string{}
	for _, f := range left {
		if _, ok := l[f.key]; !ok {
			keys = append(keys, f.key)
		}
		l[f.key] = f
	}
	for _, f := range right {
		if _, ok := l[f.key]; !ok {
			if _, ok := r[f.key]; !ok {
				keys = append(keys, f.key)
			}
		}
		r[f.key] = f
	}
	out := Comparison{Rows: []ComparisonRow{}}
	for _, k := range keys {
		x, hasA := l[k]
		y, hasB := r[k]
		label := x.label
		if !hasA {
			label = y.label
			x.value = lang(en, "无记录", "Not recorded")
		}
		if !hasB {
			y.value = lang(en, "无记录", "Not recorded")
		}
		different := !hasA || !hasB || x.value != y.value
		measured := x.measured || y.measured
		paired := x.measured && y.measured
		out.Rows = append(out.Rows, ComparisonRow{Key: k, Label: label, A: x.value, B: y.value, Different: different, Measured: measured, Paired: paired})
		if out.FirstProbeDifference == "" && different && paired {
			out.FirstProbeDifference = label
			out.NextCheck = nextCheck(x.stage, en)
		}
	}
	if out.NextCheck == "" {
		out.NextCheck = nextCheck("", en)
	}
	return out, nil
}

func RenderComparison(a, b model.Report, format string, reveal, en bool) (string, error) {
	diff, err := Compare(a, b, en)
	if err != nil {
		return "", err
	}
	// Apply the same established share boundary independently to both records.
	a = a.Share(reveal)
	b = b.Share(reveal)
	if format == "json" {
		body, e := json.MarshalIndent(struct {
			Schema     string       `json:"schema"`
			A          model.Report `json:"a"`
			B          model.Report `json:"b"`
			Comparison Comparison   `json:"comparison"`
		}{ComparisonSchema, a, b, diff}, "", "  ")
		return string(body) + "\n", e
	}
	if format != "md" {
		return "", errors.New("对照报告格式必须为 md 或 json")
	}
	var out strings.Builder
	line := func(s string, v ...any) { fmt.Fprintf(&out, s+"\n", v...) }
	line("# NetTrace · " + lang(en, "双记录对照报告", "Two-record comparison"))
	line("")
	line("- %s: %s", lang(en, "目标", "Target"), func() string {
		if reveal {
			return a.Target
		}
		return lang(en, "已隐藏", "Hidden")
	}())
	for i, r := range []model.Report{a, b} {
		line("- **%c**: %s · %s (%s) · %s UTC", 'A'+i, appLabel(r.App, en), localizedLaunch(r.LaunchContext, en),
			lang(en, "启动方式自述", "self-reported launch"), r.Created.Format("2006-01-02 15:04"))
	}
	line("")
	line("%s", lang(en, "两份独立探针记录；启动环境、时间、WSL 发行版、握手路径或设置可能不同。不代表应用登录成功，也不能证明差异原因。", "Independent probe records; launch environment, time, WSL distribution, handshake path or settings may differ. They do not prove application login success or establish causation."))
	line("")
	if diff.FirstProbeDifference != "" {
		line("%s: **%s**", lang(en, "第一处可配对的探针差异", "First paired probe difference"), diff.FirstProbeDifference)
	} else {
		line("%s", lang(en, "没有发现可配对的探针差异；未探测的路径不能视为相同。", "No paired probe difference was found; unmeasured routes must not be treated as equal."))
	}
	line("%s: %s", lang(en, "下一步验证", "Next verification"), diff.NextCheck)
	line("")
	line("| %s | A | B | %s |", lang(en, "项目", "Fact"), lang(en, "差异", "Different"))
	line("| --- | --- | --- | --- |")
	esc := func(s string) string { return strings.ReplaceAll(strings.ReplaceAll(s, "|", "\\|"), "\n", " ") }
	for _, row := range diff.Rows {
		line("| %s | %s | %s | %s |", esc(row.Label), esc(row.A), esc(row.B), fmt.Sprint(row.Different))
	}
	return out.String(), nil
}
