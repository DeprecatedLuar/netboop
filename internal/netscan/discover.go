package netscan

import (
	"bytes"
	"fmt"
	"net"
	"sort"
)

// Discover finds every device on the target network: it primes the kernel's
// ARP cache, reads it back, adds this machine (which the kernel never lists as
// its own neighbour) and returns the result ordered by address.
func Discover(t *Target) ([]Device, error) {
	if err := Prime(t); err != nil {
		return nil, fmt.Errorf("failed to probe %s: %w", t.Subnet, err)
	}

	devices, err := Neighbors(t)
	if err != nil {
		return nil, err
	}

	devices, err = withLocalDevice(devices, t)
	if err != nil {
		return nil, err
	}

	sortByIP(devices)
	return devices, nil
}

// withLocalDevice appends this machine unless it already appears in devices.
func withLocalDevice(devices []Device, t *Target) ([]Device, error) {
	for _, d := range devices {
		if d.IP == t.LocalIP {
			return devices, nil
		}
	}

	iface, err := net.InterfaceByName(t.Interface)
	if err != nil {
		return nil, fmt.Errorf("failed to look up interface %s: %w", t.Interface, err)
	}

	return append(devices, Device{
		IP:         t.LocalIP,
		MAC:        iface.HardwareAddr.String(),
		Confidence: Confirmed,
	}), nil
}

// sortByIP orders devices by numeric address, so .9 precedes .10.
func sortByIP(devices []Device) {
	sort.Slice(devices, func(i, j int) bool {
		a := net.ParseIP(devices[i].IP).To4()
		b := net.ParseIP(devices[j].IP).To4()
		return bytes.Compare(a, b) < 0
	})
}
