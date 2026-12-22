package observe

import (
	"context"
	"path/filepath"
	"unsafe"

	"golang.org/x/sys/windows"
)

var getExtendedTCPTable = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetExtendedTcpTable")

func collect(ctx context.Context, q query) snapshot {
	var s snapshot
	self, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return snapshot{partial: true}
	}
	list, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return snapshot{partial: true}
	}
	defer windows.CloseHandle(list)
	procs := make(map[uint32]windows.Handle)
	defer func() {
		for _, h := range procs {
			windows.CloseHandle(h)
		}
	}()
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))
	for err = windows.Process32First(list, &entry); err == nil; err = windows.Process32Next(list, &entry) {
		if ctx.Err() != nil {
			return s
		}
		name := executableName(windows.UTF16ToString(entry.ExeFile[:]))
		if !q.names[name] {
			continue
		}
		h, openErr := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, entry.ProcessID)
		if openErr != nil {
			s.partial = true
			continue
		}
		ok, checkErr := sameProcess(h, self.User.Sid, name)
		if checkErr != nil || !ok {
			windows.CloseHandle(h)
			s.partial = s.partial || checkErr != nil
			continue
		}
		procs[entry.ProcessID] = h
	}
	s.partial = s.partial || err != windows.ERROR_NO_MORE_FILES
	s.processes = len(procs)
	if s.processes == 0 {
		return s
	}
	for _, family := range []uint32{windows.AF_INET, windows.AF_INET6} {
		ipv6 := family == windows.AF_INET6
		if (!ipv6 && !q.v4) || ctx.Err() != nil {
			continue
		}
		data, err := ownerTable(family)
		if err != nil {
			if !(ipv6 && !q.v6 && err == windows.ERROR_NOT_SUPPORTED) {
				s.partial = true
			}
			continue
		}
		// Recheck liveness after fetching the table. A process exiting and
		// another reusing its PID must not produce an attribution.
		alive := make(map[uint32]bool, len(procs))
		for pid, h := range procs {
			status, err := windows.WaitForSingleObject(h, 0)
			if err != nil || status != uint32(windows.WAIT_TIMEOUT) {
				s.partial = true
				continue
			}
			alive[pid] = true
		}
		s.readOwnerRows(data, ipv6, q, alive)
	}
	return s
}

func sameProcess(h windows.Handle, self *windows.SID, name string) (bool, error) {
	var token windows.Token
	if err := windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token); err != nil {
		return false, err
	}
	defer token.Close()
	user, err := token.GetTokenUser()
	if err != nil || !user.User.Sid.Equals(self) {
		return false, err
	}
	// The PID may have changed owners since the Toolhelp snapshot.
	buf := make([]uint16, 32768)
	n := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return false, err
	}
	return executableName(filepath.Base(windows.UTF16ToString(buf[:n]))) == name, nil
}

func ownerTable(family uint32) ([]byte, error) {
	if err := getExtendedTCPTable.Find(); err != nil {
		return nil, err
	}
	// TCP_TABLE_OWNER_PID_CONNECTIONS excludes listeners. The result can
	// grow between calls, so retry a bounded number of times.
	const connections = 4
	var size uint32 = 4096
	for attempt := 0; attempt < 4 && size >= 4 && size <= 16<<20; attempt++ {
		data := make([]byte, size)
		status, _, _ := getExtendedTCPTable.Call(
			uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&size)),
			0, uintptr(family), connections, 0,
		)
		switch windows.Errno(status) {
		case 0:
			return data, nil
		case windows.ERROR_INSUFFICIENT_BUFFER:
			continue
		default:
			return nil, windows.Errno(status)
		}
	}
	return nil, windows.ERROR_INSUFFICIENT_BUFFER
}
