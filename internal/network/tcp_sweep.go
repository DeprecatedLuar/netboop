package network

import (
	"fmt"
	"net"
	"sync"
)

func scanSubnetTCP(subnet *net.IPNet) ([]HostInfo, error) {
	var hosts []HostInfo
	var mu sync.Mutex
	var wg sync.WaitGroup

	sem := make(chan struct{}, ConcurrencyTCPSweep)

	for ip := subnet.IP.Mask(subnet.Mask); subnet.Contains(ip); ip = nextIP(ip) {
		if isNetworkOrBroadcast(ip, subnet) {
			continue
		}

		wg.Add(1)
		go func(targetIP net.IP) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			if isHostAlive(targetIP.String()) {
				hostInfo := HostInfo{
					IP:  make(net.IP, len(targetIP)),
					MAC: "",
				}
				copy(hostInfo.IP, targetIP)

				mu.Lock()
				hosts = append(hosts, hostInfo)
				mu.Unlock()
			}
		}(dupIP(ip))
	}

	wg.Wait()
	return hosts, nil
}

func isHostAlive(ip string) bool {
	for _, port := range CommonPorts {
		address := net.JoinHostPort(ip, fmt.Sprintf("%d", port))
		conn, err := net.DialTimeout("tcp", address, TCPDialTimeout)
		if err == nil {
			conn.Close()
			return true
		}
	}
	return false
}

func nextIP(ip net.IP) net.IP {
	next := make(net.IP, len(ip))
	copy(next, ip)
	for i := len(next) - 1; i >= 0; i-- {
		next[i]++
		if next[i] != 0 {
			break
		}
	}
	return next
}

func dupIP(ip net.IP) net.IP {
	dup := make(net.IP, len(ip))
	copy(dup, ip)
	return dup
}

func isNetworkOrBroadcast(ip net.IP, subnet *net.IPNet) bool {
	if ip.Equal(subnet.IP) {
		return true
	}

	broadcast := make(net.IP, len(subnet.IP))
	for i := range subnet.IP {
		broadcast[i] = subnet.IP[i] | ^subnet.Mask[i]
	}

	return ip.Equal(broadcast)
}
