// nettrace is the terminal client. Use --help for the offline commands.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"slices"
	"strings"
	"sync"
	"syscall"

	"nettrace/internal/adapter"
	"nettrace/internal/app"
	"nettrace/internal/engine"
	"nettrace/internal/guide"
	"nettrace/internal/model"
	"nettrace/internal/probe"
	"nettrace/internal/report"
	"nettrace/internal/wsl"
)

const help = `NetTrace · 应用网络对照诊断

  nettrace check --app codex
  nettrace check --app claude --browser yes --watch 8
  nettrace check --app git --target github.com --wsl --format md
  nettrace check --target example.com --ws-path /socket --policy direct
  nettrace check --help

  nettrace apps       列出内置应用、默认目标和可用的 WSL 2 发行版
  nettrace guides     阅读本地攻略，可加 --app git、--topic tls 或 --target github.com
  nettrace example    查看模拟报告，不访问网络
  nettrace selftest   仅使用临时回环服务验证探针
  nettrace version    查看版本号

check 默认比较直连和适用代理，会向指定服务发送匿名 HEAD /。
只检查你有权访问的服务。不会发送登录信息，不跟随跳转。
SOCKS5 探针按本地 DNS 解析目标，SOCKS5H 把域名交给代理；应用实际语义可能不同。
所有报告默认隐藏目标地址。使用 --format brief 导出英文 Markdown 求助摘要。`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	code := run(ctx, os.Args[1:], os.Stdout, os.Stderr)
	stop()
	os.Exit(code)
}

func run(ctx context.Context, args []string, out, errOut io.Writer) int {
	fail := func(e error) int { fmt.Fprintln(errOut, "NetTrace ·", e); return 2 }
	if len(args) == 0 {
		fmt.Fprintln(out, help)
		return 0
	}
	switch args[0] {
	case "--help", "-h", "help":
		fmt.Fprintln(out, help)
		return 0
	case "--version", "version":
		fmt.Fprintln(out, "NetTrace", model.Version)
		return 0
	case "apps":
		for _, a := range adapter.Builtins {
			fmt.Fprintf(out, "%-8s %-14s %s\n", a.ID, a.Name, strings.Join(a.Targets, " · "))
		}
		if ds := wsl.Distributions(); len(ds) > 0 {
			fmt.Fprintln(out, "WSL 2", strings.Join(ds, " · "))
		}
		return 0
	case "check", "example", "guides", "selftest":
	default:
		return fail(errors.New("未知命令，请使用 nettrace --help"))
	}

	command := args[0]
	f := flag.NewFlagSet(command, flag.ContinueOnError)
	f.SetOutput(io.Discard)
	var r model.Request
	var showHost, useWSL bool
	var format, file, topic string
	if command == "check" || command == "guides" {
		f.StringVar(&r.App, "app", "", "应用 codex | claude | git | custom")
		f.StringVar(&r.Target, "target", "", "单个域名或 HTTP(S) 网址，默认只保留协议、主机和端口")
	}
	if command == "guides" {
		f.StringVar(&topic, "topic", "", "app | dns | tcp | proxy | tls | ws | wsl | http")
	}
	if command == "check" {
		f.StringVar(&r.Browser, "browser", "unknown", "浏览器能否打开 yes | no | unknown（用户反馈）")
		f.StringVar(&r.Policy, "policy", "compare", "compare 直连与适用代理 | direct 仅直连 | proxy 仅适用代理 | all 含例外代理")
		f.StringVar(&r.WSPath, "ws-path", "", "可选 WebSocket 路径，例如 /socket，不能包含参数或个人信息")
		f.IntVar(&r.Watch, "watch", 0, "同用户应用 TCP 观测秒数 0–60，0 关闭")
		f.IntVar(&r.Timeout, "timeout", 6, "每次解析或请求的秒数上限 1–30")
		f.BoolVar(&useWSL, "wsl", false, "对照首个可用 WSL 2 发行版（仅 Windows）")
		f.StringVar(&r.Distro, "distro", "", "指定 WSL 2 发行版并启用对照（仅 Windows）")
		f.StringVar(&r.RepoPath, "repo", "", "Git 本地仓库绝对目录（不写入报告，仅本机）")
		f.StringVar(&r.LaunchContext, "launch-context", "", "应用启动方式（自述）：standalone_terminal | integrated_terminal | desktop | extension | other")
	}
	if command != "guides" {
		f.StringVar(&format, "format", "text", "text | md | brief (英文 Markdown 摘要) | json")
		f.StringVar(&file, "out", "", "写入新文件，拒绝覆盖已有文件")
		f.BoolVar(&showHost, "show-host", false, "在报告中显示目标源站及端口")
	}
	if e := f.Parse(args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			fmt.Fprintln(out, "nettrace", command)
			f.SetOutput(out)
			f.PrintDefaults()
			return 0
		}
		return fail(errors.New("参数无效，请加 --help 查看用法"))
	}
	if f.NArg() != 0 {
		return fail(errors.New("请用 --target 指定单个目标"))
	}
	if command == "guides" {
		q := guide.Query{App: r.App, Topic: topic}
		if r.Target != "" {
			t, e := probe.ParseTarget(r.Target)
			if e != nil {
				return fail(e)
			}
			q.Site = t.Host
		}
		a, e := (guide.Library{}).Lookup(ctx, q)
		if e != nil {
			return fail(e)
		}
		if len(a) == 0 {
			fmt.Fprintln(out, "没有匹配的本地攻略，请减少筛选条件。")
		}
		for _, v := range a {
			fmt.Fprintf(out, "%s\n%s\n", v.Title, v.Summary)
			for i, s := range v.Steps {
				fmt.Fprintf(out, "  %d. %s\n", i+1, s)
			}
			fmt.Fprintln(out)
		}
		return 0
	}
	if !slices.Contains([]string{"text", "md", "brief", "json"}, format) {
		return fail(errors.New("无效的报告格式"))
	}
	var result model.Report
	if command == "example" {
		result = (&app.Session{}).Example().Report
	} else {
		if command == "selftest" {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
			defer s.Close()
			r = model.Request{App: "custom", Target: s.URL, Policy: "direct"}
		}
		if useWSL || r.Distro != "" {
			ds := wsl.Distributions()
			if len(ds) == 0 {
				return fail(errors.New("未检测到可用的 WSL 2 发行版，请使用带助手的 Windows 版"))
			}
			if r.Distro == "" {
				r.Distro = ds[0]
			} else if !slices.Contains(ds, r.Distro) {
				return fail(errors.New("未找到指定发行版，请先运行 nettrace apps"))
			}
		}
		if r.App == "" {
			r.App = "custom"
		}
		if r.Watch != 0 && r.App == "custom" {
			return fail(errors.New("连接观测需要选择 codex、claude 或 git"))
		}
		j, e := r.Validate()
		if e != nil {
			return fail(e)
		}
		if j.Service.Trimmed {
			fmt.Fprintln(errOut, "已移除目标网址中的路径、查询参数和片段。")
		}
		var progressMu sync.Mutex
		result, e = engine.RunWithProgress(ctx, j, wsl.Collect, func(scope string, active bool) {
			if active {
				name := "本机"
				if scope == "wsl" {
					name = "WSL"
				}
				progressMu.Lock()
				fmt.Fprintf(errOut, "%s已开始观测，请在 %d 秒内回到应用重试连接。\n", name, j.Watch)
				progressMu.Unlock()
			}
		})
		if e != nil {
			if ctx.Err() != nil {
				return 130
			}
			return fail(errors.New("诊断未完成"))
		}
	}
	body, e := report.Render(result, format, showHost)
	if e != nil {
		return fail(e)
	}
	if file != "" {
		fd, e := os.OpenFile(file, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if e != nil {
			return fail(errors.New("无法新建报告，请检查权限或更换文件名"))
		}
		_, e = io.WriteString(fd, body)
		if closeErr := fd.Close(); e != nil || closeErr != nil {
			return fail(errors.New("写入报告失败"))
		}
	} else if _, e := io.WriteString(out, body); e != nil {
		return fail(errors.New("输出报告失败"))
	}
	for _, env := range result.Environments {
		for _, r := range env.Routes {
			if r.Reached() {
				return 0
			}
		}
	}
	return 1
}
