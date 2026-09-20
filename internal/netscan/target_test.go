package netscan

import (
	"net"
	"testing"
)

func candidate(t *testing.T, iface, cidr string) lanCandidate {
	t.Helper()
	ip, ipNet, err := net.ParseCIDR(cidr)
	if err != nil {
		t.Fatalf("ParseCIDR(%q): %v", cidr, err)
	}
	// Interfaces report their own address with the network's mask.
	return lanCandidate{Iface: iface, Addr: &net.IPNet{IP: ip, Mask: ipNet.Mask}}
}

// machineCandidates mirrors a real host: a LAN, a /32 tunnel and a /16 bridge.
func machineCandidates(t *testing.T) []lanCandidate {
	return []lanCandidate{
		candidate(t, "docker0", "172.17.0.1/16"),
		candidate(t, "tailscale0", "100.73.155.103/32"),
		candidate(t, "wlp0s20f3", "192.168.0.150/24"),
	}
}

func TestSelectLANPicksInterfaceOwningGateway(t *testing.T) {
	got, err := selectLAN(machineCandidates(t), net.ParseIP("192.168.0.1"))
	if err != nil {
		t.Fatalf("selectLAN: %v", err)
	}
	if got.Iface != "wlp0s20f3" {
		t.Errorf("selected %s, want wlp0s20f3", got.Iface)
	}
	if ones, _ := got.Addr.Mask.Size(); ones != 24 {
		t.Errorf("prefix = /%d, want the interface's real /24", ones)
	}
}

func TestSelectLANAdoptsNonSlash24Prefix(t *testing.T) {
	candidates := []lanCandidate{candidate(t, "eth0", "10.1.2.7/22")}

	got, err := selectLAN(candidates, net.ParseIP("10.1.0.1"))
	if err != nil {
		t.Fatalf("selectLAN: %v", err)
	}
	if ones, _ := got.Addr.Mask.Size(); ones != 22 {
		t.Errorf("prefix = /%d, want /22", ones)
	}
}

func TestSelectLANNeverPicksTunnelOrBridge(t *testing.T) {
	// Even listed first, neither may win for a LAN gateway.
	for _, gw := range []string{"192.168.0.1", "192.168.0.254"} {
		got, err := selectLAN(machineCandidates(t), net.ParseIP(gw))
		if err != nil {
			t.Fatalf("selectLAN(%s): %v", gw, err)
		}
		if got.Iface == "tailscale0" || got.Iface == "docker0" {
			t.Errorf("gateway %s resolved to %s", gw, got.Iface)
		}
	}
}

func TestSelectLANErrorsWhenNoInterfaceOwnsGateway(t *testing.T) {
	if _, err := selectLAN(machineCandidates(t), net.ParseIP("203.0.113.1")); err == nil {
		t.Error("expected an error for a gateway on no known network")
	}
}

func TestSelectLANErrorsOnNoCandidates(t *testing.T) {
	if _, err := selectLAN(nil, net.ParseIP("192.168.0.1")); err == nil {
		t.Error("expected an error with no candidate interfaces")
	}
}
