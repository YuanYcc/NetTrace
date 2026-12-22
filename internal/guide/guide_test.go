package guide

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestOffline(t *testing.T) {
	ctx := context.Background()
	all, e := (Library{}).Lookup(ctx, Query{})
	if e != nil || len(all) < 11 {
		t.Fatal(e, len(all))
	}
	ids := map[string]bool{}
	for _, a := range all {
		if !validArticle(a) || ids[a.ID] {
			t.Fatalf("invalid article %+v", a)
		}
		ids[a.ID] = true
	}
	for _, s := range []string{"github.com", "enterprise.github.com", "notgithub.com"} {
		a, e := (Local{}).Lookup(ctx, Query{Site: s, Topic: "app"})
		if e != nil {
			t.Fatal(e)
		}
		found := false
		for _, item := range a {
			if item.ID == "git" {
				found = true
			}
		}
		if found == (s == "notgithub.com") {
			t.Fatal("bad domain matching")
		}
	}
}

func TestContractAndConsent(t *testing.T) {
	var n atomic.Int32
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n.Add(1)
		if r.Method != "POST" || r.URL.String() != Path || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("unexpected request")
		}
		b, _ := io.ReadAll(r.Body)
		if string(b) != `{"schema":"nettrace.guides/v1","locale":"zh-CN","site":"github.com","app":"git","topic":"tls"}` {
			t.Error(string(b))
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		json.NewEncoder(w).Encode(response{Schema: Schema, Articles: []Article{{ID: "remote-tls", Topic: "tls", Title: "核对证书", Summary: "检查证书来源", Steps: []string{"联系管理员"}}}})
	}))
	defer server.Close()
	ctx := context.Background()
	q := Query{Site: "github.com", App: "git", Topic: "tls"}
	calls := 0
	remote, e := NewRemote(server.URL, func(got Query) bool {
		calls++
		if got != q {
			t.Fatal(got)
		}
		return calls > 1
	})
	if e != nil {
		t.Fatal(e)
	}
	remote.client.Transport = server.Client().Transport
	s := Library{Online: remote}
	if a, e := s.Lookup(ctx, q); !errors.Is(e, ErrConsent) || len(a) != 1 || n.Load() != 0 {
		t.Fatal(e, n.Load())
	}
	if a, e := s.Lookup(ctx, q); e != nil || len(a) != 2 || n.Load() != 1 {
		t.Fatal(e, n.Load())
	}
	for _, bad := range []string{"https://github.com", "localhost", "10.1.2.3", "[::1]", "site.local", "a.internal", "github.com:123", "github.com/login", "u:p@github.com", "github.com?token=data", "127.0.0.1"} {
		if _, e := remote.Lookup(ctx, Query{Site: bad}); !errors.Is(e, ErrInvalid) {
			t.Errorf("accepted %q", bad)
		}
	}
	if n.Load() != 1 || calls != 2 {
		t.Fatal("traffic before consent")
	}
}

func TestUntrustedResponses(t *testing.T) {
	for _, bad := range []string{"http://server.example", "https://user@server.example", "https://site.example/other", "https://site.example?token=secret", "file://server.example", ""} {
		if _, e := NewRemote(bad, nil); e == nil {
			t.Fatal("bad origin accepted")
		}
	}
	for _, data := range []string{"redirect", strings.Repeat("x", maxResponse+1), `{"schema":"other","articles":[]}`, `{"schema":"nettrace.guides/v1","articles":[],"extra":"key"}`, `{"schema":"nettrace.guides/v1","articles":[{"id":"other","topic":"app","title":"<img>","summary":"text","steps":["text"]}]}`, `{"schema":"nettrace.guides/v1","articles":[]}{}`} {
		var n atomic.Int32
		s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			n.Add(1)
			if data == "redirect" {
				http.Redirect(w, r, "/other", 307)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, data)
		}))
		remote, e := NewRemote(s.URL, func(Query) bool { return true })
		if e != nil {
			t.Fatal(e)
		}
		remote.client.Transport = s.Client().Transport
		items, e := (Library{Online: remote}).Lookup(context.Background(), Query{Topic: "ws"})
		s.Close()
		if n.Load() != 1 || len(items) == 0 || !errors.Is(e, ErrUnavailable) {
			t.Fatal(n.Load(), len(items), e)
		}
	}
}
