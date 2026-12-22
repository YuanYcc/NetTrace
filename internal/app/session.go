// Package app owns the in-memory desktop session. No diagnostic state is written to disk.
package app

import (
	"context"
	"crypto/rand"
	"errors"
	"sync"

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
	s.mu.Unlock()

	result, err := engine.Run(ctx, j, wsl.Collect)
	s.mu.Lock()
	defer s.mu.Unlock()
	defer stop()
	s.running = nil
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
