//go:build windows || linux

package observe

import (
	"context"
	"io"
	"net"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"
)

// A separate same-user executable holds one loopback connection, so the test
// verifies both socket ownership and endpoint direction against the real OS.
func TestSampleLoopback(t *testing.T) {
	const env = "NETTRACE_OBSERVER_TEST_LOOPBACK"
	if addr := os.Getenv(env); addr != "" {
		ap, err := netip.ParseAddrPort(addr)
		if err != nil || !ap.Addr().IsLoopback() {
			t.Fatal("test child accepts only a numeric loopback peer")
		}
		c, err := net.DialTimeout("tcp", ap.String(), 5*time.Second)
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
		_, _ = io.Copy(io.Discard, c)
		return
	}
	const name = "nettrace-obs-peer" // deliberately longer than Linux comm
	path, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	child := filepath.Join(t.TempDir(), name)
	if runtime.GOOS == "windows" {
		child += ".exe"
	}
	if err := os.WriteFile(child, body, 0700); err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"127.0.0.1:0", "[::1]:0"} {
		t.Run(host, func(t *testing.T) {
			ln, err := net.Listen("tcp", host)
			if err != nil {
				if host == "[::1]:0" {
					t.Skip("IPv6 loopback unavailable")
				}
				t.Fatal(err)
			}
			defer ln.Close()
			deadline := time.Now().Add(15 * time.Second)
			ctx, cancel := context.WithDeadline(t.Context(), deadline)
			defer cancel()
			cmd := exec.CommandContext(ctx, child, "-test.run=^TestSampleLoopback$")
			cmd.Env = []string{env + "=" + ln.Addr().String()}
			cmd.Stderr = os.Stderr
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := cmd.Wait(); err != nil {
					t.Errorf("child process: %v", err)
				}
			}()
			if err := ln.(*net.TCPListener).SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			conn, err := ln.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			target := []netip.AddrPort{conn.LocalAddr().(*net.TCPAddr).AddrPort()}
			unrelated := []netip.AddrPort{conn.RemoteAddr().(*net.TCPAddr).AddrPort()}
			names := []string{name}
			got := Sample(ctx, names, target, unrelated, 100*time.Millisecond)
			if got.State != "observed" || got.Processes < 1 || !slices.Equal(got.Matches, []Match{{"target", "established"}}) {
				t.Fatalf("expected only the client's outbound connection: %+v", got)
			}
			got = Sample(ctx, names, nil, target, 0)
			if got.State != "observed" || !slices.Equal(got.Matches, []Match{{"proxy", "established"}}) {
				t.Fatalf("expected the proxy scope: %+v", got)
			}
			if got := Sample(ctx, names, unrelated, nil, 0); got.State != "no_match" {
				t.Fatalf("a different process owns the reverse socket: %+v", got)
			}
			if got := Sample(ctx, []string{"nettrace-obs-pe"}, target, nil, 0); got.State != "not_running" {
				t.Fatalf("truncated basename must not match the client: %+v", got)
			}
		})
	}
}
