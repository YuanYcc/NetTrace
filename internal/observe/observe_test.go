package observe

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"net/netip"
	"slices"
	"testing"
	"time"
)

var testPeer = netip.MustParseAddrPort("127.0.0.1:8443")

func TestQueryRejectsAmbiguousOrInvalidPeers(t *testing.T) {
	mapped := netip.MustParseAddrPort("[::ffff:127.0.0.1]:8443")
	valid := netip.MustParseAddrPort("[::1]:443")
	q, partial := makeQuery([]string{"git", "", "/path/git"}, []netip.AddrPort{testPeer, {}},
		[]netip.AddrPort{mapped, mapped, valid, valid, netip.MustParseAddrPort("[fe80::1%3]:443")})
	if !partial || len(q.names) != 1 || !q.names["git"] || len(q.peers) != 1 || q.peers[valid] != "proxy" || q.v4 || !q.v6 {
		t.Fatal("invalid or ambiguous input survived filtering")
	}
	for _, got := range []Result{
		Sample(t.Context(), nil, []netip.AddrPort{testPeer}, nil, 0),
		Sample(t.Context(), []string{"git"}, nil, nil, 0),
		Sample(t.Context(), []string{"git"}, []netip.AddrPort{testPeer}, []netip.AddrPort{mapped}, 0),
	} {
		if got.State != "unavailable" || !got.Partial || len(got.Matches) != 0 {
			t.Fatalf("empty query must not be negative evidence: %+v", got)
		}
	}
}

func TestResultStatesAndPublicFields(t *testing.T) {
	q, _ := makeQuery([]string{"private-name"}, []netip.AddrPort{testPeer}, nil)
	for _, test := range []struct {
		from snapshot
		want string
	}{
		{snapshot{}, "not_running"},
		{snapshot{processes: 1}, "no_match"},
		{snapshot{partial: true}, "unavailable"},
		{snapshot{processes: 1, partial: true}, "unavailable"},
	} {
		got := poll(t.Context(), q, false, 0, func(context.Context, query) snapshot { return test.from })
		if got.State != test.want || got.Partial != test.from.partial || got.Matches == nil {
			t.Fatalf("want %s, got %+v", test.want, got)
		}
	}
	// Evidence is de-duplicated and deterministic, even across snapshots.
	count := 0
	got := poll(t.Context(), q, false, 30*time.Millisecond, func(context.Context, query) snapshot {
		count++
		s := snapshot{processes: 1}
		s.record("proxy", "connecting")
		if count == 1 {
			s.processes = 3
			s.partial = true
		} else {
			s.record("target", "established")
		}
		return s
	})
	data, err := json.Marshal(got)
	const want = `{"state":"observed","processes":3,"matches":[{"scope":"target","state":"established"},{"scope":"proxy","state":"connecting"}],"partial":true}`
	if err != nil || string(data) != want {
		t.Fatalf("expected only the declared summary fields: %s (%v)", data, err)
	}
}

func TestCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	q, _ := makeQuery([]string{"git"}, []netip.AddrPort{testPeer}, nil)
	n := 0
	got := poll(ctx, q, false, time.Minute, func(context.Context, query) snapshot {
		n++
		cancel()
		return snapshot{processes: 1}
	})
	if got.State != "cancelled" || n != 1 {
		t.Fatalf("sampling continued after cancellation: %+v", got)
	}
	if Sample(ctx, []string{"git"}, []netip.AddrPort{testPeer}, nil, 0).State != "cancelled" {
		t.Fatal("pre-cancelled context ignored")
	}
}

func TestWindowsOwnerRows(t *testing.T) {
	proxy := netip.MustParseAddrPort("[2001:db8:1::2345]:3128")
	q, _ := makeQuery([]string{"git"}, []netip.AddrPort{testPeer}, []netip.AddrPort{proxy})
	alive := map[uint32]bool{12: true}
	var s snapshot
	// Four MIB_TCPROW_OWNER_PID rows. The remote port occupies only the
	// first two bytes of its DWORD. Local endpoints are intentionally zero.
	data := make([]byte, 4+4*24)
	binary.LittleEndian.PutUint32(data, 4)
	for i, state := range []byte{5, 5, 3, 2} {
		row := data[4+i*24:]
		row[0] = state
		copy(row[12:], testPeer.Addr().AsSlice())
		binary.BigEndian.PutUint16(row[16:], testPeer.Port())
		row[18], row[19], row[20] = 0x91, 0xab, 12
		if i == 2 {
			row[20] = 99 // A connection owned by an unrelated PID.
		}
	}
	s.readOwnerRows(data, false, q, alive)
	// One MIB_TCP6ROW_OWNER_PID row.
	data = make([]byte, 4+56)
	data[0] = 1
	copy(data[4+24:], proxy.Addr().AsSlice())
	binary.BigEndian.PutUint16(data[4+44:], proxy.Port())
	data[4+48], data[4+52] = 3, 12
	s.readOwnerRows(data, true, q, alive)
	want := []Match{{"target", "established"}, {"proxy", "connecting"}}
	if s.partial || !slices.Equal(s.matches, want) {
		t.Fatalf("unexpected Windows evidence: %+v", s)
	}
	for _, malformed := range [][]byte{nil, data[:len(data)-1], {255, 255, 255, 255}} {
		var bad snapshot
		bad.readOwnerRows(malformed, true, q, alive)
		if !bad.partial || len(bad.matches) > 0 {
			t.Fatal("truncated table should produce incomplete evidence")
		}
	}
}
