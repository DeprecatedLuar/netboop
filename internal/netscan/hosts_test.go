package netscan

import (
	"net"
	"testing"
)

func mustCIDR(t *testing.T, cidr string) *net.IPNet {
	t.Helper()
	_, subnet, err := net.ParseCIDR(cidr)
	if err != nil {
		t.Fatalf("ParseCIDR(%q): %v", cidr, err)
	}
	return subnet
}

func TestNextIP(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"simple increment", "192.168.0.1", "192.168.0.2"},
		{"octet rollover", "192.168.0.255", "192.168.1.0"},
		{"double rollover", "192.168.255.255", "192.169.0.0"},
		{"zero", "0.0.0.0", "0.0.0.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := nextIP(net.ParseIP(tt.in).To4())
			if got.String() != tt.want {
				t.Errorf("nextIP(%s) = %s, want %s", tt.in, got, tt.want)
			}
		})
	}
}

func TestNextIPDoesNotMutateInput(t *testing.T) {
	in := net.ParseIP("192.168.0.255").To4()
	nextIP(in)
	if in.String() != "192.168.0.255" {
		t.Errorf("input mutated to %s", in)
	}
}

func TestIsNetworkOrBroadcast(t *testing.T) {
	subnet := mustCIDR(t, "192.168.0.0/24")

	tests := []struct {
		ip   string
		want bool
	}{
		{"192.168.0.0", true},    // network
		{"192.168.0.255", true},  // broadcast
		{"192.168.0.1", false},   // gateway
		{"192.168.0.150", false}, // ordinary host
		{"192.168.0.254", false}, // last usable
	}

	for _, tt := range tests {
		t.Run(tt.ip, func(t *testing.T) {
			got := isNetworkOrBroadcast(net.ParseIP(tt.ip).To4(), subnet)
			if got != tt.want {
				t.Errorf("isNetworkOrBroadcast(%s) = %v, want %v", tt.ip, got, tt.want)
			}
		})
	}
}

func TestIsNetworkOrBroadcastNonSlash24(t *testing.T) {
	// /23 spans 192.168.0.0-192.168.1.255, so .0.255 is an ordinary host
	// and only .1.255 is the broadcast address.
	subnet := mustCIDR(t, "192.168.0.0/23")

	if isNetworkOrBroadcast(net.ParseIP("192.168.0.255").To4(), subnet) {
		t.Error("192.168.0.255 is a usable host in a /23, not broadcast")
	}
	if !isNetworkOrBroadcast(net.ParseIP("192.168.1.255").To4(), subnet) {
		t.Error("192.168.1.255 should be the /23 broadcast address")
	}
}

func TestHostCount(t *testing.T) {
	tests := []struct {
		cidr string
		want int
	}{
		{"192.168.0.0/24", 254},
		{"192.168.0.0/23", 510},
		{"192.168.0.0/30", 2},
		{"192.168.0.0/31", 0}, // point-to-point, no assignable hosts
		{"192.168.0.1/32", 0}, // single address
		{"172.17.0.0/16", 65534},
	}

	for _, tt := range tests {
		t.Run(tt.cidr, func(t *testing.T) {
			got := hostCount(mustCIDR(t, tt.cidr))
			if got != tt.want {
				t.Errorf("hostCount(%s) = %d, want %d", tt.cidr, got, tt.want)
			}
		})
	}
}

func TestHostIPs(t *testing.T) {
	ips := hostIPs(mustCIDR(t, "192.168.0.0/24"))

	if len(ips) != 254 {
		t.Fatalf("got %d hosts, want 254", len(ips))
	}
	if ips[0].String() != "192.168.0.1" {
		t.Errorf("first host = %s, want 192.168.0.1", ips[0])
	}
	if ips[len(ips)-1].String() != "192.168.0.254" {
		t.Errorf("last host = %s, want 192.168.0.254", ips[len(ips)-1])
	}
}

func TestHostIPsAreDistinct(t *testing.T) {
	// nextIP returns a fresh slice each call; guard against a future change
	// that reuses the backing array and leaves every entry identical.
	ips := hostIPs(mustCIDR(t, "192.168.0.0/29"))

	seen := make(map[string]bool, len(ips))
	for _, ip := range ips {
		if seen[ip.String()] {
			t.Fatalf("duplicate address %s: backing array is shared", ip)
		}
		seen[ip.String()] = true
	}
	if len(seen) != 6 {
		t.Errorf("got %d distinct hosts in a /29, want 6", len(seen))
	}
}

func TestHostIPsCrossesOctetBoundary(t *testing.T) {
	ips := hostIPs(mustCIDR(t, "192.168.0.0/23"))

	if len(ips) != 510 {
		t.Fatalf("got %d hosts, want 510", len(ips))
	}
	if ips[len(ips)-1].String() != "192.168.1.254" {
		t.Errorf("last host = %s, want 192.168.1.254", ips[len(ips)-1])
	}
}

func TestHostIPsRejectsIPv6(t *testing.T) {
	if got := hostIPs(mustCIDR(t, "fe80::/64")); got != nil {
		t.Errorf("hostIPs on IPv6 = %v, want nil", got)
	}
}
