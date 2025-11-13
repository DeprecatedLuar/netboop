package network

import (
	"fmt"
	"net"
	"syscall"
)

type ScanMethod int

const (
	ScanMethodARP ScanMethod = iota
	ScanMethodTCP
	ScanMethodICMP
)

func DetectScanMethod() (ScanMethod, error) {
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, syscall.ETH_P_ARP)
	if err != nil {
		return ScanMethodTCP, nil
	}
	syscall.Close(fd)
	return ScanMethodARP, nil
}

func (m ScanMethod) String() string {
	switch m {
	case ScanMethodARP:
		return "ARP scan (privileged)"
	case ScanMethodTCP:
		return "TCP connect sweep (unprivileged)"
	case ScanMethodICMP:
		return "ICMP ping sweep (privileged)"
	default:
		return "unknown"
	}
}

type HostInfo struct {
	IP  net.IP
	MAC string
}

func ScanSubnet(subnet *net.IPNet, method ScanMethod) ([]HostInfo, error) {
	switch method {
	case ScanMethodARP:
		return scanSubnetARP(subnet)
	case ScanMethodTCP:
		return scanSubnetTCP(subnet)
	case ScanMethodICMP:
		return scanSubnetICMP(subnet)
	default:
		return nil, fmt.Errorf("unknown scan method: %v", method)
	}
}
