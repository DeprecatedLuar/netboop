package main

import (
	"context"
	"fmt"
	"os"

	"github.com/DeprecatedLuar/netboop/internal/commands"
	"github.com/DeprecatedLuar/netboop/internal/enrich"
	"github.com/DeprecatedLuar/netboop/internal/netscan"
	"github.com/DeprecatedLuar/netboop/pkg/display"
	"github.com/DeprecatedLuar/netboop/pkg/logging"
)

func main() {
	config := commands.ParseFlags()
	logging.SetDebug(config.Debug)
	logging.SetLog(config.Log)

	stop := make(chan struct{})
	display.StartBooping(stop)

	target, devices, err := scan(config)
	close(stop)

	if err != nil {
		fmt.Fprintf(os.Stderr, "\r\033[Knetboop: %v\n", err)
		os.Exit(1)
	}

	display.StopBooping(len(devices))
	for _, device := range devices {
		display.PrintDevice(display.DeviceOutput{
			IP:          device.IP,
			Hostname:    displayName(device),
			OpenPorts:   device.OpenPorts,
			Cached:      device.Confidence == netscan.Cached,
			IsGateway:   device.IP == target.Gateway,
			IsLocalHost: device.IP == target.LocalIP,
		})
	}
}

// scan sequences the work: locate the network, discover devices, enrich them.
// It holds no logic of its own.
func scan(config *commands.Config) (*netscan.Target, []netscan.Device, error) {
	target, err := netscan.ResolveTarget()
	if err != nil {
		return nil, nil, err
	}
	logging.Info("Scanning %s on %s", target.Subnet, target.Interface)

	devices, err := netscan.Discover(target)
	if err != nil {
		return nil, nil, err
	}

	enrich.Devices(context.Background(), devices, enrich.Options{Ports: config.Ports})
	return target, devices, nil
}

// displayName prefers the hostname, falling back to the parenthesised vendor.
func displayName(d netscan.Device) string {
	if d.Hostname != "" {
		return d.Hostname
	}
	if d.Vendor != "" {
		return fmt.Sprintf("(%s)", d.Vendor)
	}
	return ""
}
