// A single-use, loopback-only fixture for testing real WSL 2 isolation on CI.
package main

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"time"
)

func main() {
	var port uint16
	if _, err := fmt.Fscan(os.Stdin, &port); err != nil || port == 0 {
		os.Exit(2)
	}
	listener, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		os.Exit(3)
	}
	fmt.Println("listener-ready")
	served := make(chan struct{}, 1)
	server := http.Server{ReadHeaderTimeout: time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "HEAD" || r.URL.Path != "/" {
			w.WriteHeader(400)
			return
		}
		w.WriteHeader(403)
		select {
		case served <- struct{}{}:
		default:
		}
	})}
	go server.Serve(listener)
	select {
	case <-time.After(45 * time.Second):
		os.Exit(4)
	case <-served:
		server.Shutdown(context.Background())
	}
}
