// Package engine runs local and WSL probes, then compares only the available evidence.
package engine

import (
	"context"
	"net/netip"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"nettrace/internal/adapter"
	"nettrace/internal/model"
	"nettrace/internal/observe"
	"nettrace/internal/probe"
)

type Companion func(context.Context, model.Job) model.Environment

func Platform() string {
	if runtime.GOOS == "windows" {
		return "windows"
	}
	if runtime.GOOS == "linux" {
		release, _ := os.ReadFile("/proc/sys/kernel/osrelease")
		if strings.Contains(strings.ToLower(string(release)), "microsoft") || os.Getenv("WSL_DISTRO_NAME") != "" {
			return "wsl"
		}
	}
	return runtime.GOOS
}

func Run(ctx context.Context, j model.Job, remote Companion) (model.Report, error) {
	start := time.Now()
	out := model.Report{
		Schema: model.Schema, Version: model.Version, Created: start.UTC(), App: j.App,
		Target: j.Service.Origin(), Scheme: j.Service.Scheme, Trimmed: j.Service.Trimmed,
		Browser: j.Browser, Policy: j.Policy, WSRequested: j.WSPath != "", Watch: j.Watch,
	}
	var wsl <-chan model.Environment
	if j.Distro != "" && remote != nil {
		ch := make(chan model.Environment, 1)
		go func() { ch <- remote(ctx, j) }()
		wsl = ch
	}
	out.Environments = []model.Environment{Local(ctx, j)}
	if wsl != nil {
		select {
		case other := <-wsl:
			out.Environments = append(out.Environments, other)
		case <-ctx.Done():
			return model.Report{}, ctx.Err()
		}
	} else if j.Distro != "" {
		out.Environments = append(out.Environments, model.Environment{Kind: "wsl", Error: "wsl_unavailable"})
	}
	if ctx.Err() != nil {
		return model.Report{}, ctx.Err()
	}
	out.Duration = time.Since(start).Milliseconds()
	out.Findings = Analyze(out)
	return out, nil
}

func Local(ctx context.Context, j model.Job) model.Environment {
	cfg := adapter.Inspect(ctx, j.Spec, j.Service)
	return RunRoutes(ctx, j, Platform(), cfg, probe.Client{Timeout: time.Duration(j.Timeout) * time.Second})
}

// RunRoutes resolves addresses before starting a shared TCP observation window.
func RunRoutes(ctx context.Context, j model.Job, kind string, cfg adapter.Snapshot, client probe.Client) model.Environment {
	routes := cfg.Routes(j.Policy)
	env := model.Environment{Kind: kind, Config: cfg.Facts, Routes: make([]probe.Result, len(routes)), Observed: observe.Result{State: "disabled", Matches: []observe.Match{}}}
	if len(routes) == 0 {
		env.Error = "no_proxy"
		return env
	}
	var group sync.WaitGroup
	plans := make([]probe.Plan, len(routes))
	for i, r := range routes {
		group.Go(func() { plans[i] = client.Prepare(ctx, j.Service, r, j.WSPath) })
	}
	group.Wait()
	if j.Watch > 0 && len(j.Spec.Processes) > 0 {
		var direct, proxy []netip.AddrPort
		for i, r := range routes {
			if r.Name == "direct" {
				direct = append(direct, plans[i].Peers()...)
			} else {
				proxy = append(proxy, plans[i].Peers()...)
			}
		}
		group.Go(func() {
			env.Observed = observe.Sample(ctx, j.Spec.Processes, direct, proxy, time.Duration(j.Watch)*time.Second)
		})
	}
	for i, p := range plans {
		group.Go(func() { env.Routes[i] = p.Run(ctx) })
	}
	group.Wait()
	return env
}
