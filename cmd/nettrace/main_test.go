package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"nettrace/internal/model"
)

func TestCLIPrivacy(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" || r.RequestURI != "/" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Error("sensitive request")
		}
		w.Header().Set("Location", "https://hidden.example/?token=private")
		w.WriteHeader(302)
	}))
	defer server.Close()
	for _, format := range []string{"text", "md", "brief", "json"} {
		var b, stderr bytes.Buffer
		code := run(context.Background(), []string{"check", "--policy", "direct", "--target", server.URL + "/personal?token=private#name", "--format", format}, &b, &stderr)
		if code != 0 {
			t.Fatal(code, stderr.String())
		}
		combined := b.String() + stderr.String()
		for _, s := range []string{"127.0.0.1", "personal", "private", "hidden.example"} {
			if strings.Contains(combined, s) {
				t.Fatal("leak", s)
			}
		}
		if format == "json" {
			var r model.Report
			if json.Unmarshal(b.Bytes(), &r) != nil || r.Target != "" || !r.Trimmed || r.Environments[0].Routes[0].HTTP.HTTP != 302 {
				t.Fatal("wrong JSON")
			}
		}
	}
}

func TestFileAndErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.md")
	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"example", "--format", "md", "--out", path}, 0},
		{[]string{"example", "--format", "md", "--out", path}, 2},
		{[]string{"check", "--target", "https://user:secret@localhost/"}, 2},
		{[]string{"check", "--app", "other"}, 2},
		{[]string{"check", "--timeout", "secret"}, 2},
		{[]string{"guides", "--app", "git"}, 0},
		{[]string{"check", "--help"}, 0},
		{[]string{"selftest"}, 0},
	} {
		var out, errs bytes.Buffer
		if got := run(context.Background(), tc.args, &out, &errs); got != tc.want {
			t.Fatalf("%v %d", tc.args, got)
		}
		if strings.Contains(out.String()+errs.String(), "secret") {
			t.Fatal("secret leak")
		}
	}
	b, e := os.ReadFile(path)
	if e != nil || !strings.Contains(string(b), "示例数据") || strings.Contains(string(b), "api.example.com") {
		t.Fatal(e)
	}
}
