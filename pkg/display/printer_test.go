package display

import (
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
)

var ansi = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)

// plain removes colour escape codes so assertions see only the visible text.
func plain(s string) string {
	return ansi.ReplaceAllString(s, "")
}

// capture runs fn and returns everything it wrote to stdout.
func capture(t *testing.T, fn func()) string {
	t.Helper()

	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("pipe: %v", err)
	}
	saved := os.Stdout
	os.Stdout = w
	t.Cleanup(func() { os.Stdout = saved })

	fn()
	w.Close()

	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return string(out)
}

func TestPrintDeviceShowsPlaceholderWhenNameEmpty(t *testing.T) {
	out := capture(t, func() { PrintDevice(DeviceOutput{IP: "192.168.0.5"}) })

	if !strings.Contains(out, "192.168.0.5") {
		t.Errorf("missing IP in %q", out)
	}
	if !strings.Contains(out, "-") {
		t.Errorf("empty hostname should render as '-', got %q", out)
	}
}

func TestPrintDeviceOmitsPortsWhenNone(t *testing.T) {
	out := capture(t, func() { PrintDevice(DeviceOutput{IP: "192.168.0.5", Hostname: "box"}) })

	if strings.Contains(plain(out), "[") {
		t.Errorf("no ports were open but output has a port list: %q", out)
	}
}

func TestPrintDeviceListsPorts(t *testing.T) {
	out := capture(t, func() {
		PrintDevice(DeviceOutput{IP: "192.168.0.5", Hostname: "box", OpenPorts: []int{22, 80}})
	})

	if !strings.Contains(out, "[22 80]") {
		t.Errorf("missing port list in %q", out)
	}
}

func TestPrintDeviceColours(t *testing.T) {
	tests := []struct {
		name string
		in   DeviceOutput
		want string
	}{
		{"gateway is yellow", DeviceOutput{IP: "1.1.1.1", Hostname: "gw", IsGateway: true}, Yellow},
		{"local host is blue", DeviceOutput{IP: "1.1.1.2", Hostname: "me", IsLocalHost: true}, Blue},
		{"confirmed vendor is cyan", DeviceOutput{IP: "1.1.1.3", Hostname: "(Acme)"}, Cyan},
		{"cached is dimmed", DeviceOutput{IP: "1.1.1.4", Hostname: "old", Cached: true}, DarkPurple},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := capture(t, func() { PrintDevice(tt.in) })
			if !strings.Contains(out, tt.want) {
				t.Errorf("output %q lacks colour %q", out, tt.want)
			}
		})
	}
}

func TestCachedVendorIsNotCyan(t *testing.T) {
	out := capture(t, func() {
		PrintDevice(DeviceOutput{IP: "1.1.1.5", Hostname: "(Acme)", Cached: true})
	})

	if strings.Contains(out, Cyan) {
		t.Errorf("a cached vendor should be dimmed, not cyan: %q", out)
	}
}

func TestGatewayColourWinsOverCached(t *testing.T) {
	out := capture(t, func() {
		PrintDevice(DeviceOutput{IP: "1.1.1.1", Hostname: "gw", IsGateway: true, Cached: true})
	})

	if !strings.Contains(out, Yellow) {
		t.Errorf("gateway should stay yellow even when cached: %q", out)
	}
}

func TestStopBoopingReportsCount(t *testing.T) {
	out := capture(t, func() { StopBooping(7) })

	if !strings.Contains(out, "7") || !strings.Contains(out, "Booped") {
		t.Errorf("unexpected summary %q", out)
	}
}
