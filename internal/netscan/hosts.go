package netscan

import "net"

// Device is a single host discovered on the local network.
type Device struct {
	IP         string
	MAC        string
	Hostname   string
	Vendor     string
	OpenPorts  []int
	Confidence Confidence
}

// hostIPs returns every assignable address in subnet, excluding the network
// and broadcast addresses. Only IPv4 subnets yield hosts.
func hostIPs(subnet *net.IPNet) []net.IP {
	start := subnet.IP.Mask(subnet.Mask).To4()
	if start == nil {
		return nil
	}

	var ips []net.IP
	for ip := start; subnet.Contains(ip); ip = nextIP(ip) {
		if isNetworkOrBroadcast(ip, subnet) {
			continue
		}
		ips = append(ips, ip)
	}
	return ips
}

// hostCount returns how many assignable host addresses subnet contains.
func hostCount(subnet *net.IPNet) int {
	ones, bits := subnet.Mask.Size()
	if bits == 0 {
		return 0
	}

	total := 1 << uint(bits-ones)
	if total <= 2 {
		return 0
	}
	return total - 2
}

// nextIP returns the address immediately following ip.
func nextIP(ip net.IP) net.IP {
	next := make(net.IP, len(ip))
	copy(next, ip)

	for i := len(next) - 1; i >= 0; i-- {
		next[i]++
		if next[i] != 0 {
			break
		}
	}
	return next
}

// isNetworkOrBroadcast reports whether ip is subnet's network or broadcast
// address, neither of which identifies a real host.
func isNetworkOrBroadcast(ip net.IP, subnet *net.IPNet) bool {
	v4 := ip.To4()
	network := subnet.IP.Mask(subnet.Mask).To4()
	if v4 == nil || network == nil {
		return false
	}

	if v4.Equal(network) {
		return true
	}

	// A 4-in-6 IPNet carries a 16-byte mask; align it with the 4-byte network.
	mask := subnet.Mask
	if len(mask) != len(network) {
		mask = mask[len(mask)-len(network):]
	}

	broadcast := make(net.IP, len(network))
	for i := range network {
		broadcast[i] = network[i] | ^mask[i]
	}
	return v4.Equal(broadcast)
}
