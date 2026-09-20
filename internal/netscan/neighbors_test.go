package netscan

import (
	"encoding/binary"
	"net"
	"syscall"
	"testing"
)

const testIfIndex = 2

// attr encodes one rtattr, padded to 4-byte alignment as the kernel does.
func attr(attrType uint16, value []byte) []byte {
	length := syscall.SizeofRtAttr + len(value)
	b := make([]byte, (length+3)&^3)
	binary.NativeEndian.PutUint16(b[0:2], uint16(length))
	binary.NativeEndian.PutUint16(b[2:4], attrType)
	copy(b[syscall.SizeofRtAttr:], value)
	return b
}

// neighMsg builds an RTM_NEWNEIGH message. A nil mac omits NDA_LLADDR, which is
// how the kernel reports INCOMPLETE and FAILED entries.
func neighMsg(ifIndex int, state uint16, entryType uint8, ip string, mac []byte) syscall.NetlinkMessage {
	data := make([]byte, sizeofNdMsg)
	data[0] = syscall.AF_INET
	binary.NativeEndian.PutUint32(data[4:8], uint32(ifIndex))
	binary.NativeEndian.PutUint16(data[8:10], state)
	data[11] = entryType

	data = append(data, attr(ndaDst, net.ParseIP(ip).To4())...)
	if mac != nil {
		data = append(data, attr(ndaLLAddr, mac)...)
	}

	return syscall.NetlinkMessage{
		Header: syscall.NlMsghdr{Type: syscall.RTM_NEWNEIGH},
		Data:   data,
	}
}

func testSubnet(t *testing.T) *net.IPNet {
	t.Helper()
	return mustCIDR(t, "192.168.0.0/24")
}

var (
	macA  = []byte{0x08, 0x8a, 0xf1, 0x02, 0x31, 0xb8}
	macB  = []byte{0xaa, 0xbb, 0xcc, 0xdd, 0xee, 0xff}
	macZ  = make([]byte, macLen)
	macIP = "192.168.0.10"
)

func TestParseNeighborsAcceptsPresentStates(t *testing.T) {
	tests := []struct {
		name  string
		state uint16
		want  Confidence
	}{
		{"reachable", nudReachable, Confirmed},
		{"permanent", nudPermanent, Confirmed},
		{"stale", nudStale, Cached},
		{"delay", nudDelay, Cached},
		{"probe", nudProbe, Cached},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msgs := []syscall.NetlinkMessage{neighMsg(testIfIndex, tt.state, rtnUnicast, macIP, macA)}

			got, err := parseNeighbors(msgs, testIfIndex, testSubnet(t))
			if err != nil {
				t.Fatalf("parseNeighbors: %v", err)
			}
			if len(got) != 1 {
				t.Fatalf("got %d devices, want 1", len(got))
			}
			if got[0].IP != macIP || got[0].MAC != "08:8a:f1:02:31:b8" {
				t.Errorf("got %s / %s", got[0].IP, got[0].MAC)
			}
			if got[0].Confidence != tt.want {
				t.Errorf("confidence = %v, want %v", got[0].Confidence, tt.want)
			}
		})
	}
}

func TestParseNeighborsRejects(t *testing.T) {
	const (
		nudIncomplete = 0x01
		nudFailed     = 0x20
		nudNoARP      = 0x40
		rtnMulticast  = 5
		otherIfIndex  = 5
	)

	tests := []struct {
		name string
		msg  syscall.NetlinkMessage
	}{
		{"incomplete has no MAC", neighMsg(testIfIndex, nudIncomplete, rtnUnicast, macIP, nil)},
		{"failed has no MAC", neighMsg(testIfIndex, nudFailed, rtnUnicast, macIP, nil)},
		{"failed docker0-style entry", neighMsg(otherIfIndex, nudFailed, rtnUnicast, "84.17.53.155", nil)},
		{"noarp multicast", neighMsg(testIfIndex, nudNoARP, rtnMulticast, "192.168.0.224", []byte{1, 0, 0x5e, 0, 0, 0x16})},
		{"wrong interface", neighMsg(otherIfIndex, nudReachable, rtnUnicast, macIP, macA)},
		{"outside subnet", neighMsg(testIfIndex, nudReachable, rtnUnicast, "10.0.0.5", macA)},
		{"all-zero MAC", neighMsg(testIfIndex, nudReachable, rtnUnicast, macIP, macZ)},
		{"present state but no MAC", neighMsg(testIfIndex, nudReachable, rtnUnicast, macIP, nil)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseNeighbors([]syscall.NetlinkMessage{tt.msg}, testIfIndex, testSubnet(t))
			if err != nil {
				t.Fatalf("parseNeighbors: %v", err)
			}
			if len(got) != 0 {
				t.Errorf("got %v, want nothing", got)
			}
		})
	}
}

func TestParseNeighborsKeepsMultipleAndStopsAtDone(t *testing.T) {
	msgs := []syscall.NetlinkMessage{
		neighMsg(testIfIndex, nudReachable, rtnUnicast, "192.168.0.1", macA),
		neighMsg(testIfIndex, nudStale, rtnUnicast, "192.168.0.133", macB),
		{Header: syscall.NlMsghdr{Type: syscall.NLMSG_DONE}},
		neighMsg(testIfIndex, nudReachable, rtnUnicast, "192.168.0.99", macA), // after DONE
	}

	got, err := parseNeighbors(msgs, testIfIndex, testSubnet(t))
	if err != nil {
		t.Fatalf("parseNeighbors: %v", err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d devices, want 2 (nothing after NLMSG_DONE)", len(got))
	}
}

func TestParseNeighborsErrors(t *testing.T) {
	t.Run("truncated message", func(t *testing.T) {
		msgs := []syscall.NetlinkMessage{{
			Header: syscall.NlMsghdr{Type: syscall.RTM_NEWNEIGH},
			Data:   make([]byte, sizeofNdMsg-1),
		}}
		if _, err := parseNeighbors(msgs, testIfIndex, testSubnet(t)); err == nil {
			t.Error("expected an error for a truncated message")
		}
	})

	t.Run("kernel error message", func(t *testing.T) {
		msgs := []syscall.NetlinkMessage{{Header: syscall.NlMsghdr{Type: syscall.NLMSG_ERROR}}}
		if _, err := parseNeighbors(msgs, testIfIndex, testSubnet(t)); err == nil {
			t.Error("expected an error for NLMSG_ERROR")
		}
	})

	t.Run("attribute longer than payload", func(t *testing.T) {
		msg := neighMsg(testIfIndex, nudReachable, rtnUnicast, macIP, macA)
		// Corrupt the first attribute's length so it overruns the buffer.
		binary.NativeEndian.PutUint16(msg.Data[sizeofNdMsg:], 200)
		if _, err := parseNeighbors([]syscall.NetlinkMessage{msg}, testIfIndex, testSubnet(t)); err == nil {
			t.Error("expected an error for an overlong attribute, not a panic")
		}
	})

	t.Run("attribute shorter than its header", func(t *testing.T) {
		msg := neighMsg(testIfIndex, nudReachable, rtnUnicast, macIP, macA)
		binary.NativeEndian.PutUint16(msg.Data[sizeofNdMsg:], 2)
		if _, err := parseNeighbors([]syscall.NetlinkMessage{msg}, testIfIndex, testSubnet(t)); err == nil {
			t.Error("expected an error for an undersized attribute")
		}
	})
}

func TestParseNeighborsSkipsUnrelatedMessageTypes(t *testing.T) {
	msgs := []syscall.NetlinkMessage{
		{Header: syscall.NlMsghdr{Type: syscall.RTM_NEWLINK}, Data: []byte{1}},
		neighMsg(testIfIndex, nudReachable, rtnUnicast, macIP, macA),
	}

	got, err := parseNeighbors(msgs, testIfIndex, testSubnet(t))
	if err != nil {
		t.Fatalf("parseNeighbors: %v", err)
	}
	if len(got) != 1 {
		t.Errorf("got %d devices, want 1", len(got))
	}
}

func TestParseAttrsHandlesPadding(t *testing.T) {
	// A 6-byte MAC is padded to 8 bytes; the next attribute must still parse.
	b := append(attr(ndaLLAddr, macA), attr(ndaDst, []byte{192, 168, 0, 1})...)

	attrs, err := parseAttrs(b)
	if err != nil {
		t.Fatalf("parseAttrs: %v", err)
	}
	if len(attrs[ndaLLAddr]) != macLen {
		t.Errorf("lladdr length = %d, want %d", len(attrs[ndaLLAddr]), macLen)
	}
	if net.IP(attrs[ndaDst]).String() != "192.168.0.1" {
		t.Errorf("dst = %v, want 192.168.0.1", attrs[ndaDst])
	}
}
