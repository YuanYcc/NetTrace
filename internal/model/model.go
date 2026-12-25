// Package model defines the versioned local bridge and report schema.
package model

import (
	"errors"
	"slices"
	"strings"
	"time"

	"nettrace/internal/adapter"
	"nettrace/internal/observe"
	"nettrace/internal/probe"
)

const Version = "0.2.0-preview.2"
const Schema = "nettrace.report/v1"

type Request struct {
	App           string `json:"app"`
	Target        string `json:"target"`
	Browser       string `json:"browser"` // yes, no or unknown. Self-reported, never a browser probe.
	WSPath        string `json:"wsPath"`
	Timeout       int    `json:"timeout"`
	Watch         int    `json:"watch"`
	Policy        string `json:"policy"`
	Distro        string `json:"distro,omitempty"`        // Windows-only opt in
	RepoPath      string `json:"repoPath,omitempty"`      // optional, Git host only; never part of a report
	LaunchContext string `json:"launchContext,omitempty"` // user-reported target application launch context
}

type Job struct {
	Request
	Service probe.Target
	Spec    adapter.Spec
}

func (r Request) Validate() (Job, error) {
	spec, ok := adapter.Find(r.App)
	if !ok {
		return Job{}, errors.New("请选择支持的应用")
	}
	r.Target = strings.TrimSpace(r.Target)
	if r.Target == "" && len(spec.Targets) > 0 {
		r.Target = spec.Targets[0]
	}
	t, e := probe.ParseTarget(r.Target)
	if e != nil {
		return Job{}, e
	}
	if e = probe.CheckWSPath(r.WSPath); e != nil {
		return Job{}, e
	}
	if r.Browser == "" {
		r.Browser = "unknown"
	}
	if r.Policy == "" {
		r.Policy = "compare"
	}
	if r.Timeout == 0 {
		r.Timeout = 6
	}
	if r.Timeout < 1 || r.Timeout > 30 || r.Watch < 0 || r.Watch > 60 {
		return Job{}, errors.New("超时范围为 1–30 秒，观测时间为 0–60 秒")
	}
	if !slices.Contains([]string{"compare", "direct", "proxy", "all"}, r.Policy) || !slices.Contains([]string{"yes", "no", "unknown"}, r.Browser) {
		return Job{}, errors.New("诊断选项无效，请重新选择")
	}
	if len(spec.Processes) == 0 {
		r.Watch = 0
	}
	if len(r.Distro) > 256 || strings.ContainsAny(r.Distro, "\x00\r\n") {
		return Job{}, errors.New("WSL 发行版名称无效")
	}
	if r.RepoPath != "" && (r.App != "git" || !adapter.ValidRepoPath(r.RepoPath)) {
		return Job{}, errors.New("Git 仓库目录必须是本地绝对路径")
	}
	if r.LaunchContext != "" && !slices.Contains([]string{"unknown", "standalone_terminal", "integrated_terminal", "desktop", "extension", "other"}, r.LaunchContext) {
		return Job{}, errors.New("应用启动方式无效")
	}
	r.Target = t.Origin()
	return Job{r, t, spec}, nil
}

type Environment struct {
	Kind     string         `json:"kind"`
	Error    string         `json:"error,omitempty"`
	Routes   []probe.Result `json:"routes"`
	Config   adapter.Facts  `json:"config"`
	Observed observe.Result `json:"observed"`
}

type Finding struct {
	Code        string   `json:"code"`
	Level       string   `json:"level"`
	Title       string   `json:"title"`
	Detail      string   `json:"detail"`
	Steps       []string `json:"steps"`
	Guide       string   `json:"guide"`
	Environment string   `json:"environment,omitempty"`
	Route       string   `json:"route,omitempty"`
}

type Report struct {
	Schema        string        `json:"schema"`
	Version       string        `json:"version"`
	Created       time.Time     `json:"created"`
	Duration      int64         `json:"duration"`
	App           string        `json:"app"`
	LaunchContext string        `json:"launchContext,omitempty"`
	Browser       string        `json:"browser"`
	Target        string        `json:"target,omitempty"`
	Scheme        string        `json:"scheme"`
	Trimmed       bool          `json:"trimmed"`
	Policy        string        `json:"policy"`
	WSRequested   bool          `json:"wsRequested"`
	Watch         int           `json:"watch"`
	Environments  []Environment `json:"environments"`
	Findings      []Finding     `json:"findings"`
	Example       bool          `json:"example,omitempty"`
}

// Share removes even the normalized origin unless the user opts in.
func (r Report) Share(reveal bool) Report {
	if !reveal {
		r.Target = ""
	}
	r.Created = r.Created.UTC().Truncate(time.Minute)
	return r
}
