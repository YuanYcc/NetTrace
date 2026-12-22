package observe

import (
	"encoding/binary"
	"net/netip"
	"os"
	"slices"
	"testing"
)

func TestProcPeers(t *testing.T) {
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Skip("little-endian Linux fixtures")
	}
	for raw, expected := range map[string]string{
		"0100007F:20FB":                         "127.0.0.1:8443",
		"0000000000000000FFFF00000100007F:01BB": "127.0.0.1:443",
		"B80D0120000000000000000001000000:0050": "[2001:db8::1]:80",
		"0100007F:0000":                         "",
		"0100007F:zzzz":                         "",
		"0100007X:1234":                         "",
		"ABC:1234":                              "",
		"":                                      "",
	} {
		got, ok := procPeer(raw)
		if ok != (expected != "") || (ok && got.String() != expected) {
			t.Errorf("procPeer(%q) = %v, %t, want %q", raw, got, ok, expected)
		}
	}
}

func TestProcFiltering(t *testing.T) {
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Skip("little-endian Linux fixtures")
	}
	root := t.TempDir()
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, sub := range []string{"/self/ns", "/self/net", "/42/ns", "/42/fd"} {
		check(os.MkdirAll(root+sub, 0700))
	}
	check(os.Symlink("net:[3]", root+"/self/ns/net"))
	check(os.Symlink("net:[3]", root+"/42/ns/net"))
	check(os.Symlink("/bin/git-remote-https", root+"/42/exe"))
	check(os.WriteFile(root+"/42/comm", []byte("git-remote-http\n"), 0600))
	check(os.Symlink("socket:[123]", root+"/42/fd/5"))
	const table = "sl local_address rem_address st tx_queue tr retrnsmt uid timeout inode\n" +
		"1: 00:00 0100007F:20FB 01 0 0 0 0 0 234\n" + // Unrelated inode
		"2: 00:00 0100007F:20FB 02 0 0 0 0 0 123\n"
	check(os.WriteFile(root+"/self/net/tcp", []byte(table), 0600))
	q, _ := makeQuery([]string{"git-remote-https"}, []netip.AddrPort{testPeer}, nil)
	s := collectProc(t.Context(), q, root)
	if s.partial || s.processes != 1 || !slices.Equal(s.matches, []Match{{"target", "connecting"}}) {
		t.Fatalf("unexpected proc evidence: %+v", s)
	}
	// The same 15-byte comm belongs to a different full executable name.
	other, _ := makeQuery([]string{"git-remote-http"}, []netip.AddrPort{testPeer}, nil)
	if s := collectProc(t.Context(), other, root); s.processes != 0 || len(s.matches) != 0 {
		t.Fatalf("comm truncation caused a false positive: %+v", s)
	}
	// Reused FD and stale socket ownership must not become evidence.
	var stale snapshot
	stale.readProcTCP(t.Context(), q, root+"/self/net/tcp", map[string]string{"234": root + "/42/fd/5"})
	if !stale.partial || len(stale.matches) != 0 {
		t.Fatalf("stale socket: %+v", stale)
	}
	check(os.Remove(root + "/self/net/tcp"))
	if s := collectProc(t.Context(), q, root); !s.partial || len(s.matches) != 0 {
		t.Fatalf("missing TCP table: %+v", s)
	}
	check(os.WriteFile(root+"/self/net/tcp", []byte(table), 0600))
	check(os.Remove(root + "/42/ns/net"))
	check(os.Symlink("net:[4]", root+"/42/ns/net"))
	if s := collectProc(t.Context(), q, root); !s.partial || len(s.matches) != 0 {
		t.Fatalf("other network namespace: %+v", s)
	}
}

func TestShortProcessNameWithVersionedExecutable(t *testing.T) {
	dir := t.TempDir()
	if err := os.Symlink("/versions/1.2.3", dir+"/exe"); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]bool{"claude": true, "node": false, "claude-helper": false} {
		if err := os.WriteFile(dir+"/comm", []byte(name+"\n"), 0600); err != nil {
			t.Fatal(err)
		}
		got, err := selectedProcess(dir, map[string]bool{"claude": true})
		if err != nil || got != want {
			t.Errorf("comm %q: got %t, %v, want %t", name, got, err, want)
		}
	}
}
