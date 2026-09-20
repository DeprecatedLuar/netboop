package netscan

import (
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
)

const (
	// Kernel NUD states. An entry only carries a hardware address once the
	// kernel has resolved one, so these are the states that mean "host present".
	nudReachable = 0x02
	nudStale     = 0x04
	nudDelay     = 0x08
	nudProbe     = 0x10
	nudPermanent = 0x80

	// rtnUnicast filters out the multicast and broadcast pseudo-entries the
	// kernel keeps alongside real neighbours (224.0.0.22, 239.255.255.250).
	rtnUnicast = 1

	// Neighbour attribute types carried in the netlink message body.
	ndaDst    = 1
	ndaLLAddr = 2

	// sizeofNdMsg is the fixed header preceding a neighbour message's
	// attributes: family, 3 bytes padding, ifindex, state, flags, type.
	sizeofNdMsg = 12

	macLen = 6
)

// Confidence records how sure the kernel is that a neighbour is still present.
type Confidence int

const (
	// Confirmed: the kernel verified this neighbour within the last
	// net.ipv4.neigh.default.base_reachable_time_ms (30s by default).
	Confirmed Confidence = iota

	// Cached: a resolved entry the kernel has not re-verified. It is at most
	// net.ipv4.neigh.default.gc_stale_time (60s) old before being collected,
	// so it may name a host that has just left the network.
	Cached
)

// Neighbors reads the kernel's neighbour table and returns the hosts it holds
// for the target interface and subnet. The kernel does the listening; we only
// read the result.
func Neighbors(t *Target) ([]Device, error) {
	iface, err := net.InterfaceByName(t.Interface)
	if err != nil {
		return nil, fmt.Errorf("failed to look up interface %s: %w", t.Interface, err)
	}

	rib, err := syscall.NetlinkRIB(syscall.RTM_GETNEIGH, syscall.AF_INET)
	if err != nil {
		return nil, fmt.Errorf("failed to query the kernel neighbour table: %w", err)
	}

	msgs, err := syscall.ParseNetlinkMessage(rib)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the netlink response: %w", err)
	}

	return parseNeighbors(msgs, iface.Index, t.Subnet)
}

// parseNeighbors turns raw neighbour messages into devices, keeping only
// resolved unicast entries on the given interface and inside the given subnet.
func parseNeighbors(msgs []syscall.NetlinkMessage, ifIndex int, subnet *net.IPNet) ([]Device, error) {
	var devices []Device

	for _, msg := range msgs {
		switch msg.Header.Type {
		case syscall.NLMSG_DONE:
			return devices, nil
		case syscall.NLMSG_ERROR:
			return nil, fmt.Errorf("kernel reported an error reading the neighbour table")
		case syscall.RTM_NEWNEIGH:
		default:
			continue
		}

		if len(msg.Data) < sizeofNdMsg {
			return nil, fmt.Errorf("neighbour message truncated: %d bytes", len(msg.Data))
		}

		entryIfIndex := int(int32(binary.NativeEndian.Uint32(msg.Data[4:8])))
		state := binary.NativeEndian.Uint16(msg.Data[8:10])
		entryType := msg.Data[11]

		if entryIfIndex != ifIndex || entryType != rtnUnicast || !isPresent(state) {
			continue
		}

		attrs, err := parseAttrs(msg.Data[sizeofNdMsg:])
		if err != nil {
			return nil, err
		}

		device, ok := deviceFromAttrs(attrs, state, subnet)
		if !ok {
			continue
		}
		devices = append(devices, device)
	}

	return devices, nil
}

// deviceFromAttrs builds a Device from one neighbour's attributes, reporting
// false when the entry lacks a usable address pair.
func deviceFromAttrs(attrs map[uint16][]byte, state uint16, subnet *net.IPNet) (Device, bool) {
	dst, ok := attrs[ndaDst]
	if !ok || len(dst) != net.IPv4len {
		return Device{}, false
	}

	ip := net.IP(dst)
	if !subnet.Contains(ip) {
		return Device{}, false
	}

	lladdr, ok := attrs[ndaLLAddr]
	if !ok || len(lladdr) != macLen || isZeroMAC(lladdr) {
		return Device{}, false
	}

	return Device{
		IP:         ip.String(),
		MAC:        net.HardwareAddr(lladdr).String(),
		Confidence: confidenceOf(state),
	}, true
}

// parseAttrs walks the 4-byte-aligned rtattr list following a netlink header.
// The standard library cannot do this for neighbour messages: its
// ParseNetlinkRouteAttr rejects RTM_NEWNEIGH with EINVAL.
func parseAttrs(b []byte) (map[uint16][]byte, error) {
	attrs := make(map[uint16][]byte)

	for len(b) >= syscall.SizeofRtAttr {
		length := int(binary.NativeEndian.Uint16(b[0:2]))
		attrType := binary.NativeEndian.Uint16(b[2:4])

		if length < syscall.SizeofRtAttr || length > len(b) {
			return nil, fmt.Errorf("malformed netlink attribute: length %d in %d bytes", length, len(b))
		}
		attrs[attrType] = b[syscall.SizeofRtAttr:length]

		aligned := (length + 3) &^ 3
		if aligned >= len(b) {
			break
		}
		b = b[aligned:]
	}

	return attrs, nil
}

// isPresent reports whether a NUD state means the host is on the network.
func isPresent(state uint16) bool {
	return state&(nudReachable|nudStale|nudDelay|nudProbe|nudPermanent) != 0
}

// confidenceOf grades a NUD state by how recently the kernel verified it.
func confidenceOf(state uint16) Confidence {
	if state&(nudReachable|nudPermanent) != 0 {
		return Confirmed
	}
	return Cached
}

func isZeroMAC(mac []byte) bool {
	for _, b := range mac {
		if b != 0 {
			return false
		}
	}
	return true
}
