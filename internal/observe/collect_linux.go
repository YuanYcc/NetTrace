package observe

import (
	"bufio"
	"context"
	"encoding/binary"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func collect(ctx context.Context, q query) snapshot {
	return collectProc(ctx, q, "/proc")
}

func collectProc(ctx context.Context, q query, root string) snapshot {
	var s snapshot
	entries, err := os.ReadDir(root)
	if err != nil {
		return snapshot{partial: true}
	}
	// Limit the inode index to socket FDs of selected same-user processes.
	sockets := make(map[string]string)
	uid := uint32(os.Geteuid())
	namespace, nsErr := os.Readlink(root + "/self/ns/net")
	for _, entry := range entries {
		if ctx.Err() != nil {
			return s
		}
		if _, err := strconv.ParseUint(entry.Name(), 10, 32); err != nil || !entry.IsDir() {
			continue
		}
		dir := root + "/" + entry.Name()
		info, err := entry.Info()
		if err != nil {
			s.partial = s.partial || !vanished(err)
			continue
		}
		if info.Sys().(*syscall.Stat_t).Uid != uid {
			continue
		}
		ok, err := selectedProcess(dir, q.names)
		if err != nil {
			s.partial = s.partial || !vanished(err)
			continue
		}
		if !ok {
			continue
		}
		s.processes++
		// Do not compare sockets from another network namespace with the
		// addresses resolved in this one.
		ns, err := os.Readlink(dir + "/ns/net")
		if nsErr != nil || err != nil || ns != namespace {
			s.partial = true
			continue
		}
		fds, err := os.ReadDir(dir + "/fd")
		if err != nil {
			s.partial = true
			continue
		}
		for _, fd := range fds {
			if ctx.Err() != nil {
				return s
			}
			path := dir + "/fd/" + fd.Name()
			link, err := os.Readlink(path)
			if err != nil {
				s.partial = s.partial || !vanished(err)
				continue
			}
			if strings.HasPrefix(link, "socket:[") && strings.HasSuffix(link, "]") {
				sockets[link[8:len(link)-1]] = path
			}
		}
	}
	if len(sockets) == 0 {
		return s
	}
	if q.v4 {
		s.readProcTCP(ctx, q, root+"/self/net/tcp", sockets)
	}
	// IPv4 connections on dual-stack sockets appear as mapped addresses here.
	s.readProcTCP(ctx, q, root+"/self/net/tcp6", sockets)
	return s
}

func vanished(err error) bool {
	return errors.Is(err, os.ErrNotExist) || errors.Is(err, syscall.ESRCH)
}

func selectedProcess(dir string, names map[string]bool) (bool, error) {
	comm, err := os.ReadFile(dir + "/comm")
	if err != nil {
		return false, err
	}
	short := strings.TrimSuffix(string(comm), "\n")
	// The process name can be a symlink's basename (e.g. claude) while
	// /proc/pid/exe resolves to a version number. Match exact names only.
	if len(short) != 15 {
		return names[short], nil
	}
	// Linux comm is truncated at 15 bytes. Both git-remote-http and
	// git-remote-https may have the same short name. Confirm the executable
	// basename only for ambiguous names. Never inspect argv or the environment.
	for name := range names {
		if strings.HasPrefix(name, short) {
			exe, err := os.Readlink(dir + "/exe")
			if err != nil {
				return false, err
			}
			return names[strings.TrimSuffix(filepath.Base(exe), " (deleted)")], nil
		}
	}
	return false, nil
}

func (s *snapshot) readProcTCP(ctx context.Context, q query, path string, sockets map[string]string) {
	f, err := os.Open(path)
	if err != nil {
		if !q.v6 && strings.HasSuffix(path, "/tcp6") && errors.Is(err, os.ErrNotExist) {
			return // Kernel without IPv6 support.
		}
		s.partial = true
		return
	}
	defer f.Close()
	rows := bufio.NewScanner(f)
	if !rows.Scan() || !strings.Contains(rows.Text(), "inode") {
		s.partial = true
		return
	}
	for rows.Scan() {
		if ctx.Err() != nil {
			return
		}
		fields := strings.Fields(rows.Text())
		if len(fields) < 10 {
			s.partial = true
			continue
		}
		fd, owned := sockets[fields[9]]
		if !owned || fields[3] == "0A" { // LISTEN has no remote peer.
			continue
		}
		peer, ok := procPeer(fields[2])
		if !ok {
			s.partial = true
			continue
		}
		scope := q.peers[peer]
		if scope == "" {
			continue
		}
		// Verify the FD still owns the socket after the table read, in case
		// a fast exit or FD/inode reuse raced the snapshot.
		link, err := os.Readlink(fd)
		if err != nil || link != "socket:["+fields[9]+"]" {
			s.partial = true
			continue
		}
		state := "other"
		switch fields[3] {
		case "01":
			state = "established"
		case "02": // SYN_SENT
			state = "connecting"
		}
		s.record(scope, state)
	}
	s.partial = s.partial || rows.Err() != nil
}

func procPeer(remote string) (netip.AddrPort, bool) {
	addr, port, ok := strings.Cut(remote, ":")
	if !ok || (len(addr) != 8 && len(addr) != 32) || len(port) != 4 {
		return netip.AddrPort{}, false
	}
	n, err := strconv.ParseUint(port, 16, 16)
	if err != nil || n == 0 {
		return netip.AddrPort{}, false
	}
	// /proc renders addresses as one or four native-endian 32-bit words.
	var raw [16]byte
	for i := 0; i < len(addr); i += 8 {
		word, err := strconv.ParseUint(addr[i:i+8], 16, 32)
		if err != nil {
			return netip.AddrPort{}, false
		}
		binary.NativeEndian.PutUint32(raw[i/2:], uint32(word))
	}
	ip, _ := netip.AddrFromSlice(raw[:len(addr)/2])
	return netip.AddrPortFrom(ip.Unmap(), uint16(n)), true
}
