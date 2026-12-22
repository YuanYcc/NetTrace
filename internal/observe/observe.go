// Package observe correlates selected local processes with TCP peers. It does
// not open connections or inspect payloads, command lines or environments.
// A match is evidence of an address and port, not a hostname or a request.
// Names can be changed. Shared addresses and short-lived connections also
// limit what can be inferred.
package observe

import (
	"context"
	"net/netip"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Match is one distinct kind of evidence, not a connection count.
type Match struct {
	Scope string `json:"scope"` // target or proxy
	State string `json:"state"` // established, connecting or other
}

// Result deliberately omits identifiers, addresses, paths and raw OS errors.
type Result struct {
	State     string  `json:"state"`     // observed, no_match, not_running, unavailable or cancelled
	Processes int     `json:"processes"` // peak concurrent count of visible matching processes
	Matches   []Match `json:"matches"`
	Partial   bool    `json:"partial"` // at least one endpoint or snapshot could not be checked
}

type query struct {
	names  map[string]bool
	peers  map[netip.AddrPort]string
	v4, v6 bool
}

func executableName(name string) string {
	if runtime.GOOS == "windows" {
		return strings.TrimSuffix(strings.ToLower(name), ".exe")
	}
	return name
}

func makeQuery(names []string, targets, proxies []netip.AddrPort) (query, bool) {
	q := query{names: make(map[string]bool), peers: make(map[netip.AddrPort]string)}
	partial := false
	for _, name := range names {
		name = executableName(name)
		if name == "" || strings.ContainsAny(name, "/\\\x00") {
			partial = true
			continue
		}
		q.names[name] = true
	}
	add := func(peers []netip.AddrPort, scope string) {
		for _, peer := range peers {
			ip := peer.Addr().Unmap()
			if !ip.IsValid() || ip.IsUnspecified() || ip.IsMulticast() || ip.Zone() != "" || peer.Port() == 0 {
				partial = true
				continue
			}
			peer = netip.AddrPortFrom(ip, peer.Port())
			if prev, exists := q.peers[peer]; exists && prev != scope {
				// An identical endpoint cannot distinguish a proxy from a target.
				q.peers[peer] = ""
				partial = true
				continue
			}
			q.peers[peer] = scope
		}
	}
	add(targets, "target")
	add(proxies, "proxy")
	for peer, scope := range q.peers {
		if scope == "" {
			delete(q.peers, peer)
			continue
		}
		q.v4 = q.v4 || peer.Addr().Is4()
		q.v6 = q.v6 || peer.Addr().Is6()
	}
	return q, partial
}

type snapshot struct {
	processes int
	partial   bool
	matches   []Match
}

func (s *snapshot) record(scope, state string) {
	m := Match{Scope: scope, State: state}
	if scope != "" && !slices.Contains(s.matches, m) {
		s.matches = append(s.matches, m)
	}
}

// Sample checks same-user processes by name, without requiring elevation.
// A nonpositive window takes a single snapshot. A positive window
// also samples at its end and at most four times a second in between. A negative
// result only describes the visible processes and snapshots in this window.
func Sample(ctx context.Context, names []string, targets, proxies []netip.AddrPort, window time.Duration) Result {
	q, partial := makeQuery(names, targets, proxies)
	return poll(ctx, q, partial, window, collect)
}

func poll(ctx context.Context, q query, partial bool, window time.Duration, read func(context.Context, query) snapshot) Result {
	out := Result{State: "unavailable", Matches: []Match{}, Partial: partial}
	if ctx.Err() != nil {
		out.State = "cancelled"
		return out
	}
	if len(q.names) == 0 || len(q.peers) == 0 {
		out.Partial = true
		return out
	}
	end := time.Now().Add(window)
	seen := make(map[Match]bool)
	completeProcess, scanFailed := false, false
	for ctx.Err() == nil {
		s := read(ctx, q)
		out.Processes = max(out.Processes, s.processes)
		scanFailed = scanFailed || s.partial
		completeProcess = completeProcess || (s.processes > 0 && !s.partial)
		for _, m := range s.matches {
			seen[m] = true
		}
		delay := min(time.Until(end), 250*time.Millisecond)
		if delay <= 0 {
			break
		}
		select {
		case <-ctx.Done():
		case <-time.After(delay):
		}
	}
	out.Partial = out.Partial || scanFailed
	for _, scope := range []string{"target", "proxy"} {
		for _, state := range []string{"established", "connecting", "other"} {
			m := Match{Scope: scope, State: state}
			if seen[m] {
				out.Matches = append(out.Matches, m)
			}
		}
	}
	switch {
	case ctx.Err() != nil:
		out.State = "cancelled"
	case len(out.Matches) != 0:
		out.State = "observed"
	case completeProcess:
		out.State = "no_match"
	case out.Processes == 0 && !scanFailed:
		out.State = "not_running"
	}
	return out
}
