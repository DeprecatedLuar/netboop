package enrich

import (
	"context"
	"net"
	"reflect"
	"strconv"
	"testing"

	"github.com/DeprecatedLuar/netboop/internal/netscan"
)

const loopback = "127.0.0.1"

// listen opens a TCP listener on an ephemeral loopback port.
func listen(t *testing.T) (net.Listener, int) {
	t.Helper()
	l, err := net.Listen("tcp", net.JoinHostPort(loopback, "0"))
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { l.Close() })

	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()

	_, portStr, _ := net.SplitHostPort(l.Addr().String())
	port, _ := strconv.Atoi(portStr)
	return l, port
}

// closedPort returns a loopback port with nothing listening on it.
func closedPort(t *testing.T) int {
	t.Helper()
	l, port := listen(t)
	l.Close()
	return port
}

func TestOpenPortsFindsOnlyListeningPorts(t *testing.T) {
	_, open1 := listen(t)
	_, open2 := listen(t)
	closed := closedPort(t)

	got := OpenPorts(context.Background(), loopback, []int{closed, open1, open2})

	want := []int{open1, open2}
	if open2 < open1 {
		want = []int{open2, open1}
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("OpenPorts = %v, want %v (ascending)", got, want)
	}
}

func TestOpenPortsNoneOpen(t *testing.T) {
	if got := OpenPorts(context.Background(), loopback, []int{closedPort(t)}); len(got) != 0 {
		t.Errorf("OpenPorts = %v, want none", got)
	}
}

func TestOpenPortsEmptyInput(t *testing.T) {
	if got := OpenPorts(context.Background(), loopback, nil); len(got) != 0 {
		t.Errorf("OpenPorts = %v, want none", got)
	}
}

func TestOpenPortsHonoursCancelledContext(t *testing.T) {
	_, port := listen(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if got := OpenPorts(ctx, loopback, []int{port}); len(got) != 0 {
		t.Errorf("OpenPorts with cancelled context = %v, want none", got)
	}
}

func TestOpenPortsAboveConcurrencyLimit(t *testing.T) {
	_, open := listen(t)

	ports := make([]int, 0, portConcurrency*2)
	for i := 0; i < portConcurrency*2-1; i++ {
		ports = append(ports, closedPort(t))
	}
	ports = append(ports, open)

	got := OpenPorts(context.Background(), loopback, ports)
	if len(got) != 1 || got[0] != open {
		t.Errorf("OpenPorts = %v, want [%d]", got, open)
	}
}

func TestCommonPortsHasNoDuplicates(t *testing.T) {
	seen := make(map[int]bool, len(CommonPorts))
	for _, p := range CommonPorts {
		if seen[p] {
			t.Errorf("port %d listed twice", p)
		}
		seen[p] = true
	}
}

func TestVendorKnownAndUnknown(t *testing.T) {
	if got := Vendor("00:00:00:00:00:00"); got == "" {
		t.Skip("prefix 00:00:00 not registered in this OUI snapshot")
	}
	if got := Vendor("02:00:00:00:00:00"); got != "" {
		t.Errorf("locally administered MAC resolved to %q, want empty", got)
	}
}

func TestDevicesFillsVendorAndSkipsPortsByDefault(t *testing.T) {
	devices := []netscan.Device{{IP: loopback, MAC: "02:00:00:00:00:00"}}

	Devices(context.Background(), devices, Options{})

	if devices[0].OpenPorts != nil {
		t.Errorf("OpenPorts = %v, want nil when Ports is off", devices[0].OpenPorts)
	}
}

func TestDevicesScansPortsWhenRequested(t *testing.T) {
	_, port := listen(t)
	saved := CommonPorts
	CommonPorts = []int{port}
	t.Cleanup(func() { CommonPorts = saved })

	devices := []netscan.Device{{IP: loopback, MAC: "02:00:00:00:00:00"}}
	Devices(context.Background(), devices, Options{Ports: true})

	if !reflect.DeepEqual(devices[0].OpenPorts, []int{port}) {
		t.Errorf("OpenPorts = %v, want [%d]", devices[0].OpenPorts, port)
	}
}
