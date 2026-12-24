// Package app owns the in-memory desktop session. No diagnostic state is written to disk.
package app

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"
	"time"

	"nettrace/internal/adapter"
	"nettrace/internal/engine"
	"nettrace/internal/guide"
	"nettrace/internal/model"
	"nettrace/internal/report"
	"nettrace/internal/wsl"
)

type Info struct {
	Version  string          `json:"version"`
	Platform string          `json:"platform"`
	Distros  []string        `json:"distros"`
	Apps     []adapter.Spec  `json:"apps"`
	Guides   []guide.Article `json:"guides"`
}
type Item struct {
	ID     string       `json:"id"`
	Report model.Report `json:"report"`
}

const MaxHistory = 12

type Session struct {
	mu      sync.Mutex
	running context.CancelFunc
	items   []Item
	windows map[string]time.Time
}

func (s *Session) Info() (Info, error) {
	articles, err := (guide.Library{}).Lookup(context.Background(), guide.Query{})
	return Info{model.Version, engine.Platform(), wsl.Distributions(), adapter.Builtins, articles}, err
}

func (s *Session) Check(r model.Request) (Item, error) {
	j, err := r.Validate()
	if err != nil {
		return Item{}, err
	}
	s.mu.Lock()
	if s.running != nil {
		s.mu.Unlock()
		return Item{}, errors.New("已有诊断正在进行")
	}
	ctx, stop := context.WithCancel(context.Background())
	s.running = stop
	s.windows = map[string]time.Time{}
	if j.Watch > 0 {
		s.windows["host"] = time.Time{}
		if j.Distro != "" {
			s.windows["wsl"] = time.Time{}
		}
	}
	s.mu.Unlock()

	result, err := engine.RunWithProgress(ctx, j, wsl.Collect, func(scope string, active bool) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if ctx.Err() != nil {
			return
		}
		if active {
			s.windows[scope] = time.Now().Add(time.Duration(j.Watch) * time.Second)
		} else {
			delete(s.windows, scope)
		}
	})
	s.mu.Lock()
	defer s.mu.Unlock()
	defer stop()
	s.running = nil
	s.windows = nil
	if err != nil || ctx.Err() != nil {
		return Item{}, errors.New("诊断已停止")
	}
	item := Item{rand.Text(), result}
	s.items = append([]Item{item}, s.items...)
	if len(s.items) > MaxHistory {
		s.items[MaxHistory] = Item{}
		s.items = s.items[:MaxHistory]
	}
	return item, nil
}

// Progress returns -1 while resolving endpoints, positive seconds during real
// observation, and zero when a scope is inactive. No fake completion percentage.
func (s *Session) Progress() map[string]int {
	s.mu.Lock()
	defer s.mu.Unlock()
	result := map[string]int{"host": 0, "wsl": 0}
	for scope, end := range s.windows {
		if end.IsZero() {
			result[scope] = -1
			continue
		}
		if d := time.Until(end); d > 0 {
			result[scope] = int((d + time.Second - 1) / time.Second)
		}
	}
	return result
}

func (s *Session) Cancel() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.running == nil {
		return false
	}
	s.running()
	return true
}
func (s *Session) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items = nil
}

func (s *Session) Example() Item { return Item{"example", example()} }

func (s *Session) Export(id, format string, reveal bool) (string, error) {
	if id == "example" {
		return report.Render(example(), format, reveal)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, item := range s.items {
		if item.ID == id {
			return report.Render(item.Report, format, reveal)
		}
	}
	return "", errors.New("此报告已从本次会话中清除")
}

// pairedReports obtains a consistent pair from in-memory history. The examples
// and same-record requests never become genuine comparisons.
func (s *Session) pairedReports(a, b string) (model.Report, model.Report, error) {
	if a == b || a == "example" || b == "example" {
		return model.Report{}, model.Report{}, errors.New("请选择两份不同的实际记录")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var first, second model.Report
	for _, item := range s.items {
		if item.ID == a {
			first = item.Report
		}
		if item.ID == b {
			second = item.Report
		}
	}
	if first.Target == "" || second.Target == "" {
		return model.Report{}, model.Report{}, errors.New("记录已从本次会话中清除")
	}
	return first, second, nil
}

func (s *Session) Compare(a, b string) (report.Comparison, error) {
	first, second, err := s.pairedReports(a, b)
	if err != nil {
		return report.Comparison{}, err
	}
	return report.Compare(first, second, false)
}

func (s *Session) ExportComparison(a, b, format string, reveal, english bool) (string, error) {
	first, second, err := s.pairedReports(a, b)
	if err != nil {
		return "", err
	}
	return report.RenderComparison(first, second, format, reveal, english)
}
