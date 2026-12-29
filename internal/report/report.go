// Package report formats only the structured, privacy-filtered report.
// It never receives raw certificates, HTTP messages, process names or environment values.
package report

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"nettrace/internal/adapter"
	"nettrace/internal/model"
	"nettrace/internal/probe"
)

func Render(r model.Report, format string, reveal bool) (string, error) {
	r = r.Share(reveal)
	switch format {
	case "json":
		raw, e := json.MarshalIndent(r, "", "  ")
		return string(raw) + "\n", e
	case "brief":
		return brief(r), nil
	case "md", "text":
		return markdown(r, format == "text"), nil
	default:
		return "", errors.New("报告格式必须为 text、md、brief 或 json")
	}
}

var Names = map[string]string{
	"windows": "Windows", "wsl": "WSL", "linux": "Linux", "darwin": "macOS",
	"direct": "直连", "system": "系统代理", "env": "环境代理", "git": "Git 代理", "claude": "Claude 代理",
	"yes": "能打开", "no": "打不开", "unknown": "不确定",
	"compare": "直连与适用代理", "all": "直连与全部代理（含例外）", "proxy": "仅适用代理", "direct-mode": "仅直连",
	"disabled": "未开启", "not_running": "未发现匹配的应用进程", "no_match": "发现应用进程，采样期间未匹配到连接",
	"observed": "匹配到 TCP 连接", "cancelled": "已停止", "unavailable": "证据不足，无法观测",
	"established": "已建立", "connecting": "正在连接", "other": "其他状态", "target": "目标地址",
	"ok": "通过", "skip": "未验证", "fail": "失败", "notice": "有响应",
}

func stage(s probe.Stage) string {
	if s.Code == "ip_literal" {
		return "无需解析"
	}
	t := Names[s.State]
	if s.HTTP != 0 {
		t += fmt.Sprintf(" %d", s.HTTP)
	}
	if s.State == probe.OK && s.MS > 0 {
		t += fmt.Sprintf(" (%d ms)", s.MS)
	}
	if s.Code != "" {
		t += " " + s.Code
	}
	return t
}

func markdown(r model.Report, plain bool) string {
	var b strings.Builder
	line := func(template string, v ...any) { fmt.Fprintf(&b, template+"\n", v...) }
	heading := func(title string) {
		if plain {
			line("\n%s", title)
		} else {
			line("\n## %s\n", title)
		}
	}
	app, _ := adapter.Find(r.App)
	target := r.Target
	if target == "" {
		target = "已隐藏"
	}
	mark := "# "
	if plain {
		mark = ""
	}
	line("%sNetTrace · 网络诊断报告", mark)
	if r.Example {
		line("\n**示例数据 · 本报告不包含真实测量**")
	}
	line("\n- 应用　%s", app.Name)
	line("- 目标　%s（%s）", target, strings.ToUpper(r.Scheme))
	line("- 浏览器　%s（用户反馈）", Names[r.Browser])
	if r.LaunchContext != "" {
		line("- 应用启动方式（自述）　%s", launchLabel(r.LaunchContext))
	}
	policy := r.Policy
	if policy == "direct" {
		policy = "direct-mode"
	}
	line("- 对照方式　%s", Names[policy])
	if r.WSRequested {
		line("- WebSocket　已指定路径，报告省略路径")
	} else {
		line("- WebSocket　未指定路径，未验证")
	}
	line("- 时间　%s UTC · NetTrace %s", r.Created.Format("2006-01-02 15:04"), r.Version)
	heading("排查线索")
	for i, f := range r.Findings {
		source := strings.TrimSpace(Names[f.Environment] + " " + Names[f.Route])
		if source != "" {
			source = " [" + source + "]"
		}
		line("%d. %s%s (%s)", i+1, f.Title, source, f.Code)
		line("   %s", f.Detail)
		for _, s := range f.Steps {
			line("   - %s", s)
		}
	}
	heading("独立探针")
	if !plain {
		line("| 环境与路径 | DNS | TCP | 代理 | TLS | HTTP | WS |")
		line("| --- | --- | --- | --- | --- | --- | --- |")
	}
	for _, e := range r.Environments {
		if e.Error != "" {
			if plain {
				line("%s · %s", Names[e.Kind], e.Error)
			} else {
				line("| %s · %s | — | — | — | — | — | — |", Names[e.Kind], e.Error)
			}
			continue
		}
		for _, p := range e.Routes {
			proxy, tls := stage(p.Proxy), stage(p.TLS)
			if p.Name == "direct" {
				proxy = "不适用"
			}
			if r.Scheme == "http" {
				tls = "不适用"
			}
			location := Names[e.Kind] + " · " + Names[p.Name]
			if p.Bypassed {
				location += "（例外对照）"
			}
			if plain {
				line("%s　DNS %s · TCP %s · 代理 %s · TLS %s · HTTP %s · WS %s", location, stage(p.DNS), stage(p.TCP), proxy, tls, stage(p.HTTP), stage(p.WS))
			} else {
				line("| %s | %s | %s | %s | %s | %s | %s |", location, stage(p.DNS), stage(p.TCP), proxy, tls, stage(p.HTTP), stage(p.WS))
			}
		}
	}
	line("\n代理路径的 DNS 和 TCP 指向代理本身。HTTP 只测试匿名 HEAD /，不跟随跳转。")
	for _, e := range r.Environments {
		for _, route := range e.Routes {
			if route.TargetDNS == nil {
				continue
			}
			mode := "本地解析（仅尝试首个地址）"
			if route.DNSMode == "proxy" {
				mode = "由代理解析，未单独验证"
			}
			line("- %s · %s · 目标 DNS：%s · %s", Names[e.Kind], Names[route.Name], mode, stage(*route.TargetDNS))
		}
	}
	heading("进程观测与配置")
	for _, e := range r.Environments {
		if strings.HasPrefix(e.Error, "wsl_") {
			line("- WSL　未取得样本")
			continue
		}
		o := e.Observed
		suffix := ""
		if o.Partial {
			suffix = "（采样不完整）"
		}
		line("- %s　%s%s", Names[e.Kind], Names[o.State], suffix)
		for _, m := range o.Matches {
			scope := "代理地址"
			if m.Scope == "target" {
				scope = "目标地址"
			}
			line("  - %s · %s", scope, Names[m.State])
		}
		for _, route := range e.Routes {
			if route.IPv4 != "" && route.IPv6 != "" {
				line("  - %s · IPv4 %s · IPv6 %s", Names[route.Name], route.IPv4, route.IPv6)
			}
		}
		if e.Config.GitContext != "" {
			line("  - Git 配置范围　%s", gitLabel(e.Config.GitContext))
		}
		for _, c := range e.Config.Certs {
			line("  - CA %s · %s", c.Source, c.State)
		}
		if len(e.Config.Proxies) > 0 {
			line("  - 代理来源　%s", strings.Join(e.Config.Proxies, ", "))
		}
		if len(e.Config.Bypassed) > 0 {
			line("  - 命中例外　%s", strings.Join(e.Config.Bypassed, ", "))
		}
		if len(e.Config.Notes) > 0 {
			line("  - 配置线索　%s", strings.Join(e.Config.Notes, ", "))
		}
	}
	line("\n探针结果不能证明应用请求或登录成功。进程观测仅按同一用户的进程名和远端地址匹配，共享地址、短连接及包装进程可能影响判断。")
	return b.String()
}
