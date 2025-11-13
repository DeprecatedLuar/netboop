package network

import (
	"fmt"
	"net"

	"github.com/endobit/oui"
)

func LookupHostname(ip string) string {
	names, err := net.LookupAddr(ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	hostname := names[0]
	if len(hostname) > 0 && hostname[len(hostname)-1] == '.' {
		hostname = hostname[:len(hostname)-1]
	}
	return hostname
}

func LookupVendor(mac string) string {
	vendor := oui.Vendor(mac)
	if vendor == "" {
		return ""
	}
	return vendor
}

func ScanPorts(ip string, ports []int) []int {
	var openPorts []int

	for _, port := range ports {
		address := net.JoinHostPort(ip, fmt.Sprintf("%d", port))
		conn, err := net.DialTimeout("tcp", address, PortScanTimeout)
		if err == nil {
			conn.Close()
			openPorts = append(openPorts, port)
		}
	}

	return openPorts
}
