package observe

import (
	"encoding/binary"
	"net/netip"
)

// readOwnerRows decodes the documented MIB_TCP[6]TABLE_OWNER_PID layouts.
// DWORD counts, states and PIDs are little-endian. Addresses and the first
// two bytes of each port DWORD use network order. Keep this parser portable
// so CI on Linux can also check Windows fixtures.
// https://learn.microsoft.com/windows/win32/api/tcpmib/ns-tcpmib-mib_tcprow_owner_pid
// https://learn.microsoft.com/windows/win32/api/tcpmib/ns-tcpmib-mib_tcp6row_owner_pid
func (s *snapshot) readOwnerRows(data []byte, ipv6 bool, q query, alive map[uint32]bool) {
	stride, addrAt, portAt, stateAt := 24, 12, 16, 0
	if ipv6 {
		stride, addrAt, portAt, stateAt = 56, 24, 44, 48
	}
	if len(data) < 4 || binary.LittleEndian.Uint32(data) > uint32((len(data)-4)/stride) {
		s.partial = true
		return
	}
	count := int(binary.LittleEndian.Uint32(data))
	for i := 0; i < count; i++ {
		row := data[4+i*stride : 4+(i+1)*stride]
		if !alive[binary.LittleEndian.Uint32(row[stride-4:])] {
			continue
		}
		var ip netip.Addr
		if ipv6 {
			ip = netip.AddrFrom16([16]byte(row[addrAt : addrAt+16])).Unmap()
		} else {
			ip = netip.AddrFrom4([4]byte(row[addrAt : addrAt+4]))
		}
		port := binary.BigEndian.Uint16(row[portAt:])
		scope := q.peers[netip.AddrPortFrom(ip, port)]
		if scope == "" {
			continue
		}
		switch binary.LittleEndian.Uint32(row[stateAt:]) {
		case 2: // MIB_TCP_STATE_LISTEN
			continue
		case 3: // MIB_TCP_STATE_SYN_SENT
			s.record(scope, "connecting")
		case 5: // MIB_TCP_STATE_ESTAB
			s.record(scope, "established")
		default:
			s.record(scope, "other")
		}
	}
}
