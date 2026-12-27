package probe

import (
	"context"
	"net"
	"net/netip"
	"testing"
)

func TestDialBlackholedIPv6ReportsTimeout(t *testing.T) {
	orig := dialContext
	t.Cleanup(func() { dialContext = orig })
	dialContext = func(ctx context.Context, addr string) (net.Conn, error) {
		if addr == "127.0.0.1:443" {
			c1, c2 := net.Pipe()
			t.Cleanup(func() { _ = c2.Close() })
			return c1, nil
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}

	var r Result
	peers := []netip.AddrPort{
		netip.MustParseAddrPort("127.0.0.1:443"),
		netip.MustParseAddrPort("[::1]:443"),
	}
	conn, err := dial(context.Background(), peers, &r)
	if err != nil {
		t.Fatalf("expected IPv4 connection to succeed, got %v", err)
	}
	_ = conn.Close()
	if r.IPv4 != OK {
		t.Fatalf("expected IPv4 ok, got %q", r.IPv4)
	}
	if r.IPv6 != "tcp_timeout" {
		t.Fatalf("expected blackholed IPv6 tcp_timeout, got %q", r.IPv6)
	}
}

func TestDialParentCancelStillSkips(t *testing.T) {
	orig := dialContext
	t.Cleanup(func() { dialContext = orig })
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	dialContext = func(ctx context.Context, _ string) (net.Conn, error) {
		return nil, ctx.Err()
	}

	var r Result
	peers := []netip.AddrPort{
		netip.MustParseAddrPort("127.0.0.1:443"),
		netip.MustParseAddrPort("[::1]:443"),
	}
	if _, err := dial(ctx, peers, &r); err == nil {
		t.Fatal("expected canceled dial to fail")
	}
	if r.IPv4 != Skip || r.IPv6 != Skip {
		t.Fatalf("expected both families skip on parent cancel, got ipv4=%q ipv6=%q", r.IPv4, r.IPv6)
	}
}
