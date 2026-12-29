package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"nettrace/internal/model"
)

func TestSession(t *testing.T) {
	s := &Session{}
	info, e := s.Info()
	if e != nil || len(info.Apps) != 4 || len(info.Guides) < 10 {
		t.Fatal("metadata unavailable")
	}
	if _, e = json.Marshal(info); e != nil {
		t.Fatal(e)
	}
	if s.Example().Report.Example != true || len(s.items) != 0 {
		t.Fatal("example in real history")
	}
	if finds := s.Example().Report.Findings; len(finds) == 0 || finds[0].Code != "wsl_proxy_loopback" {
		t.Fatal("example should retain a genuine paired proxy scenario")
	}
	url := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer url.Close()
	var first, last string
	for i := range MaxHistory + 1 {
		item, e := s.Check(model.Request{Target: url.URL, App: "custom", Policy: "direct"})
		if e != nil || item.Report.Example {
			t.Fatal(e)
		}
		if i == 0 {
			first = item.ID
		}
		last = item.ID
	}
	if len(s.items) != MaxHistory {
		t.Fatal(len(s.items))
	}
	if _, e := s.Export(first, "md", false); e == nil {
		t.Fatal("expired report still available")
	}
	if txt, e := s.Export(last, "md", false); e != nil || strings.Contains(txt, url.URL) {
		t.Fatal(e)
	}
	if txt, e := s.Export(last, "json", true); e != nil || !strings.Contains(txt, url.URL) {
		t.Fatal(e)
	}
	if txt, e := s.Export(last, "brief", false); e != nil || !strings.Contains(txt, "204 (ok)") || strings.Contains(txt, url.URL) {
		t.Fatal("invalid redacted support brief", e)
	}
	s.Clear()
	for _, format := range []string{"md", "brief", "json"} {
		if _, e := s.Export(last, format, false); e == nil {
			t.Fatal("history not cleared", format)
		}
	}
}

func TestCancellation(t *testing.T) {
	s := &Session{}
	started := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { close(started); <-r.Context().Done() }))
	defer server.Close()
	request := model.Request{Target: server.URL, App: "custom", Policy: "direct"}
	done := make(chan error, 1)
	go func() { _, e := s.Check(request); done <- e }()
	select {
	case <-started:
	case <-time.After(3 * time.Second):
		t.Fatal("no request")
	}
	if _, e := s.Check(request); e == nil {
		t.Fatal("concurrent check should not start")
	}
	if !s.Cancel() {
		t.Fatal("cancel ignored")
	}
	select {
	case err := <-done:
		if err == nil || len(s.items) != 0 || s.Cancel() {
			t.Fatal("cancelled check saved")
		}
	case <-time.After(time.Second):
		t.Fatal("slow cancellation")
	}
}
