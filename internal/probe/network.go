package probe

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"net"
	"net/netip"
	"slices"
	"sync/atomic"
	"time"
)

func elapsed(t time.Time) int64  { return time.Since(t).Milliseconds() }
func pass(start time.Time) Stage { return Stage{State: OK, MS: elapsed(start)} }
func fail(start time.Time, code string) Stage {
	return Stage{State: Fail, Code: code, MS: elapsed(start)}
}

func classify(prefix string, err error) string {
	var cert x509.CertificateInvalidError
	var host x509.HostnameError
	var ca x509.UnknownAuthorityError
	var n net.Error
	switch {
	case errors.As(err, &cert) && cert.Reason == x509.Expired:
		return prefix + "_time"
	case errors.As(err, &host):
		return prefix + "_hostname"
	case errors.As(err, &ca):
		return prefix + "_untrusted"
	case refused(err):
		return prefix + "_refused"
	case errors.Is(err, context.DeadlineExceeded) || errors.As(err, &n) && n.Timeout():
		return prefix + "_timeout"
	default:
		return prefix + "_failed"
	}
}

func (c Client) lookup(ctx context.Context, t Target) ([]netip.AddrPort, Stage) {
	start := time.Now()
	if ip, e := netip.ParseAddr(t.Host); e == nil {
		return []netip.AddrPort{netip.AddrPortFrom(ip.Unmap(), t.Port)}, Stage{State: Skip, Code: "ip_literal"}
	}
	resolver := c.Resolver
	if resolver == nil {
		resolver = net.DefaultResolver
	}
	ips, err := resolver.LookupNetIP(ctx, "ip", t.Host)
	if err != nil || len(ips) == 0 {
		return nil, fail(start, classify("dns", err))
	}
	peers := make([]netip.AddrPort, 0, 8)
	for _, ip := range ips {
		if !ip.IsValid() {
			continue
		}
		p := netip.AddrPortFrom(ip.Unmap(), t.Port)
		if !slices.Contains(peers, p) {
			peers = append(peers, p)
		}
		if len(peers) == 32 {
			break
		}
	}
	if len(peers) == 0 {
		return nil, fail(start, "dns_failed")
	}
	return peers, pass(start)
}

var dialContext = func(ctx context.Context, addr string) (net.Conn, error) {
	var d net.Dialer
	return d.DialContext(ctx, "tcp", addr)
}

// Open at most two addresses per family. The first success carries the request.
// A small grace period catches a broken second stack without delaying a healthy one.
func dial(ctx context.Context, peers []netip.AddrPort, r *Result) (net.Conn, error) {
	type attempt struct {
		family int
		conn   net.Conn
		err    error
	}
	var groups [2][]string
	for _, peer := range peers {
		f := 0
		if peer.Addr().Is6() {
			f = 1
		}
		if len(groups[f]) < 2 {
			groups[f] = append(groups[f], peer.String())
		}
	}
	dialctx, stop := context.WithCancel(ctx)
	defer stop()
	var graceExpired atomic.Bool
	pending := 0
	done := make(chan attempt, 2)
	for family, group := range groups {
		if len(group) == 0 {
			continue
		}
		pending++
		go func() {
			var a attempt
			a.family = family
			for _, addr := range group {
				a.conn, a.err = dialContext(dialctx, addr)
				if a.err == nil || dialctx.Err() != nil {
					break
				}
			}
			done <- a
		}()
	}
	var first net.Conn
	var last error
	var grace *time.Timer
	for range pending {
		a := <-done
		state := OK
		if a.err != nil {
			state = classify("tcp", a.err)
			if errors.Is(a.err, context.Canceled) {
				if graceExpired.Load() && ctx.Err() == nil {
					state = "tcp_timeout"
				} else {
					state = Skip
				}
			}
			last = a.err
		} else if first == nil {
			first = a.conn
			grace = time.AfterFunc(500*time.Millisecond, func() {
				graceExpired.Store(true)
				stop()
			})
		} else {
			a.conn.Close()
		}
		if a.family == 0 {
			r.IPv4 = state
		} else {
			r.IPv6 = state
		}
	}
	if grace != nil {
		grace.Stop()
	}
	if first != nil {
		return first, nil
	}
	if last == nil {
		last = errors.New("no peers")
	}
	return nil, last
}

func (c Client) secure(ctx context.Context, conn net.Conn, host string) (net.Conn, error) {
	tlsConn := tls.Client(conn, &tls.Config{ServerName: host, RootCAs: c.Roots, MinVersion: tls.VersionTLS12, NextProtos: []string{"http/1.1"}})
	if err := tlsConn.HandshakeContext(ctx); err != nil {
		return nil, err
	}
	return tlsConn, nil
}
