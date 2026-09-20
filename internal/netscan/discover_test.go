package netscan

import (
	"errors"
	"testing"
)

func TestSortByIPIsNumeric(t *testing.T) {
	devices := []Device{{IP: "192.168.0.100"}, {IP: "192.168.0.9"}, {IP: "192.168.0.10"}, {IP: "192.168.0.2"}}

	sortByIP(devices)

	want := []string{"192.168.0.2", "192.168.0.9", "192.168.0.10", "192.168.0.100"}
	for i, d := range devices {
		if d.IP != want[i] {
			t.Fatalf("position %d = %s, want %s (lexical sort would put .100 before .2)", i, d.IP, want[i])
		}
	}
}

func TestReportFailures(t *testing.T) {
	boom := errors.New("boom")

	tests := []struct {
		name     string
		total    int
		failures []error
		wantErr  bool
	}{
		{"none failed", 254, nil, false},
		{"some failed is not fatal", 254, []error{boom, boom}, false},
		{"all failed is fatal", 3, []error{boom, boom, boom}, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := reportFailures(tt.total, tt.failures)
			if (err != nil) != tt.wantErr {
				t.Errorf("reportFailures err = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestReportFailuresWrapsFirstError(t *testing.T) {
	boom := errors.New("boom")
	err := reportFailures(1, []error{boom})
	if !errors.Is(err, boom) {
		t.Errorf("err = %v, want it to wrap the cause", err)
	}
}
