package network

import (
	"net"
	"sync"
	"time"

	"github.com/go-ping/ping"
)

func scanSubnetICMP(subnet *net.IPNet) ([]HostInfo, error) {
	var hosts []HostInfo
	var mu sync.Mutex
	var wg sync.WaitGroup

	sem := make(chan struct{}, 100)

	for ip := subnet.IP.Mask(subnet.Mask); subnet.Contains(ip); ip = nextIP(ip) {
		if isNetworkOrBroadcast(ip, subnet) {
			continue
		}

		wg.Add(1)
		go func(targetIP net.IP) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			if isHostReachable(targetIP.String()) {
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

func isHostReachable(ip string) bool {
	pinger, err := ping.NewPinger(ip)
	if err != nil {
		return false
	}

	pinger.Count = 1
	pinger.Timeout = 500 * time.Millisecond
	pinger.SetPrivileged(true)

	err = pinger.Run()
	if err != nil {
		return false
	}

	stats := pinger.Statistics()
	return stats.PacketsRecv > 0
}
