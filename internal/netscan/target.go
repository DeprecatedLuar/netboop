package netscan

import (
	"fmt"
	"net"
	"os"

	"github.com/jackpal/gateway"
)

const (
	// MaxScanHosts caps how large a subnet netboop will sweep. The kernel bounds
	// its neighbour table with net.ipv4.neigh.default.gc_thresh3 (1024 by
	// default), so a larger sweep would evict entries as fast as it found them.
	MaxScanHosts = 1024
)

// Target describes the network to scan: the interface holding the default
// route, that interface's subnet, and our own address on it.
type Target struct {
	Interface string
	Subnet    *net.IPNet
	Gateway   string
	LocalIP   string
}

// lanCandidate is one interface address considered as the scan target.
type lanCandidate struct {
	Iface string
	Addr  *net.IPNet
}

// ResolveTarget locates the LAN to scan by following the default route to the
// interface that owns it, then adopting that interface's actual prefix length.
// This is what keeps a /32 tunnel or a /16 bridge from being mistaken for the LAN.
func ResolveTarget() (*Target, error) {
	gatewayIP, err := gateway.DiscoverGateway()
	if err != nil {
		return nil, fmt.Errorf("failed to discover default gateway: %w", err)
	}

	candidates, err := lanCandidates()
	if err != nil {
		return nil, err
	}

	lan, err := selectLAN(candidates, gatewayIP)
	if err != nil {
		return nil, err
	}

	subnet := &net.IPNet{
		IP:   lan.Addr.IP.Mask(lan.Addr.Mask),
		Mask: lan.Addr.Mask,
	}

	if n := hostCount(subnet); n > MaxScanHosts {
		return nil, fmt.Errorf(
			"refusing to scan %s on %s: %d hosts exceeds the limit of %d",
			subnet, lan.Iface, n, MaxScanHosts)
	}

	return &Target{
		Interface: lan.Iface,
		Subnet:    subnet,
		Gateway:   gatewayIP.String(),
		LocalIP:   lan.Addr.IP.String(),
	}, nil
}

// selectLAN picks the candidate whose network contains the gateway address.
func selectLAN(candidates []lanCandidate, gatewayIP net.IP) (lanCandidate, error) {
	for _, c := range candidates {
		if c.Addr.Contains(gatewayIP) {
			return c, nil
		}
	}
	return lanCandidate{}, fmt.Errorf("no interface owns the gateway address %s", gatewayIP)
}

// lanCandidates lists the IPv4 addresses of every up, non-loopback interface.
func lanCandidates() ([]lanCandidate, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("failed to list network interfaces: %w", err)
	}

	var candidates []lanCandidate
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok || ipNet.IP.To4() == nil {
				continue
			}
			candidates = append(candidates, lanCandidate{Iface: iface.Name, Addr: ipNet})
		}
	}
	return candidates, nil
}

// LocalHostname returns this machine's hostname, or an empty string if it
// cannot be determined.
func LocalHostname() string {
	hostname, err := os.Hostname()
	if err != nil {
		return ""
	}
	return hostname
}
