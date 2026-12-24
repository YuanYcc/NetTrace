//go:build uitest

// A test-only Wails transport for Playwright. This target cannot probe arbitrary
// hosts, proxies, or WSL and is never included in the desktop or CLI builds.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"nettrace/internal/app"
	"nettrace/internal/model"
)

const addr = "127.0.0.1:4319"
const origin = "http://" + addr

func main() {
	session := &app.Session{}
	files := http.FileServer(http.Dir("dist"))
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if r.Host != addr {
			w.WriteHeader(403)
			return
		}
		if r.Method == "HEAD" && r.URL.Path == "/" {
			w.WriteHeader(204)
			return
		}
		if r.URL.Path == "/ws-denied" {
			w.WriteHeader(403)
			return
		}
		if r.Method == "GET" {
			files.ServeHTTP(w, r)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json" || r.Header.Get("X-NetTrace-Test") != "1" {
			w.WriteHeader(403)
			return
		}
		var data struct {
			Input   model.Request `json:"input"`
			ID      string        `json:"id"`
			Other   string        `json:"other"`
			English bool          `json:"english"`
			Format  string        `json:"format"`
			Reveal  bool          `json:"reveal"`
		}
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&data) != nil {
			w.WriteHeader(400)
			return
		}
		var out any
		var err error
		switch r.URL.Path {
		case "/Info":
			out, err = session.Info()
		case "/Example":
			out = session.Example()
		case "/Export":
			out, err = session.Export(data.ID, data.Format, data.Reveal)
		case "/Compare":
			out, err = session.Compare(data.ID, data.Other)
		case "/ExportComparison":
			out, err = session.ExportComparison(data.ID, data.Other, data.Format, data.Reveal, data.English)
		case "/Progress":
			out = session.Progress()
		case "/Cancel":
			out = session.Cancel()
		case "/Clear":
			session.Clear()
		case "/Check":
			j, e := data.Input.Validate()
			if e != nil || j.Target != origin || j.Distro != "" || j.RepoPath != "" || j.Policy != "direct" || j.Watch > 8 || (j.WSPath != "" && j.WSPath != "/ws-denied") {
				http.Error(w, "测试仅支持本机直连", 400)
				return
			}
			out, err = session.Check(data.Input)
		default:
			w.WriteHeader(404)
			return
		}
		if err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	})
	if _, e := os.Stat("dist/index.html"); e != nil {
		panic("Build frontend/dist before testing")
	}
	server := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 4 * time.Second}
	fmt.Println("Serving the loopback-only UI fixture on", origin)
	if e := server.ListenAndServe(); e != nil {
		panic(e)
	}
}
