package network

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"net"
	"syscall"
	"time"

	"github.com/DeprecatedLuar/netboop/pkg/logging"
)

func scanSubnetARP(subnet *net.IPNet) ([]HostInfo, error) {
	iface, err := getInterfaceForSubnet(subnet)
	if err != nil {
		return nil, fmt.Errorf("failed to find interface for subnet: %w", err)
	}

	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_RAW, int(htons(syscall.ETH_P_ARP)))
	if err != nil {
		return nil, fmt.Errorf("failed to create raw socket (need root): %w", err)
	}
	defer syscall.Close(fd)

	if err := syscall.BindToDevice(fd, iface.Name); err != nil {
		return nil, fmt.Errorf("failed to bind to device: %w", err)
	}

	srcIP, err := getInterfaceIP(iface)
	if err != nil {
		return nil, fmt.Errorf("failed to get interface IP: %w", err)
	}

	responses := make(chan HostInfo, ARPResponseBufferSize)
	done := make(chan struct{})

	go listenARPReplies(fd, responses, done)

	for ip := subnet.IP.Mask(subnet.Mask); subnet.Contains(ip); ip = nextIP(ip) {
		if isNetworkOrBroadcast(ip, subnet) {
			continue
		}

		packet := buildARPRequest(iface.HardwareAddr, srcIP, ip)
		addr := syscall.SockaddrLinklayer{
			Protocol: htons(syscall.ETH_P_ARP),
			Ifindex:  iface.Index,
		}

		if err := syscall.Sendto(fd, packet, 0, &addr); err != nil {
			continue
		}

		time.Sleep(ARPPacketDelay)
	}

	time.Sleep(ARPReplyWaitTime)
	close(done)

	var hosts []HostInfo
	for host := range responses {
		hosts = append(hosts, host)
	}

	return hosts, nil
}

func listenARPReplies(fd int, responses chan<- HostInfo, done <-chan struct{}) {
	buf := make([]byte, 1500)
	seen := make(map[string]bool)

	timeout := syscall.Timeval{
		Sec:  int64(ARPSocketTimeout.Seconds()),
		Usec: int64(ARPSocketTimeout.Microseconds() % 1000000),
	}
	syscall.SetsockoptTimeval(fd, syscall.SOL_SOCKET, syscall.SO_RCVTIMEO, &timeout)

	for {
		select {
		case <-done:
			close(responses)
			return
		default:
			n, _, err := syscall.Recvfrom(fd, buf, 0)
			if err != nil {
				continue
			}

			if n < 42 {
				continue
			}

			etherType := binary.BigEndian.Uint16(buf[12:14])
			if etherType != syscall.ETH_P_ARP {
				continue
			}

			opCode := binary.BigEndian.Uint16(buf[20:22])
			if opCode != 2 {
				continue
			}

			senderMAC := net.HardwareAddr(buf[22:28])
			senderIP := net.IP(buf[28:32])
			targetMAC := net.HardwareAddr(buf[32:38])
			targetIP := net.IP(buf[38:42])

			logging.Debug("ARP Op=%d | Sender: %s (%s) | Target: %s (%s)",
				opCode, senderIP, senderMAC, targetIP, targetMAC)

			ipStr := senderIP.String()
			if !seen[ipStr] {
				seen[ipStr] = true
				logging.Debug("  → Accepting %s (first time)", ipStr)

				ipCopy := make(net.IP, len(senderIP))
				copy(ipCopy, senderIP)

				responses <- HostInfo{
					IP:  ipCopy,
					MAC: senderMAC.String(),
				}
			} else {
				logging.Debug("  → Skipping %s (duplicate)", ipStr)
			}
		}
	}
}

func buildARPRequest(srcMAC net.HardwareAddr, srcIP, dstIP net.IP) []byte {
	buf := new(bytes.Buffer)

	binary.Write(buf, binary.BigEndian, [6]byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff})
	buf.Write(srcMAC)
	binary.Write(buf, binary.BigEndian, uint16(syscall.ETH_P_ARP))

	binary.Write(buf, binary.BigEndian, uint16(1))
	binary.Write(buf, binary.BigEndian, uint16(syscall.ETH_P_IP))
	binary.Write(buf, binary.BigEndian, uint8(6))
	binary.Write(buf, binary.BigEndian, uint8(4))
	binary.Write(buf, binary.BigEndian, uint16(1))

	buf.Write(srcMAC)
	buf.Write(srcIP.To4())
	buf.Write([]byte{0, 0, 0, 0, 0, 0})
	buf.Write(dstIP.To4())

	return buf.Bytes()
}

func getInterfaceForSubnet(subnet *net.IPNet) (*net.Interface, error) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range ifaces {
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			ipNet, ok := addr.(*net.IPNet)
			if !ok {
				continue
			}

			if subnet.Contains(ipNet.IP) {
				return &iface, nil
			}
		}
	}

	return nil, fmt.Errorf("no interface found for subnet %s", subnet)
}

func getInterfaceIP(iface *net.Interface) (net.IP, error) {
	addrs, err := iface.Addrs()
	if err != nil {
		return nil, err
	}

	for _, addr := range addrs {
		ipNet, ok := addr.(*net.IPNet)
		if !ok {
			continue
		}

		if ipNet.IP.To4() != nil {
			return ipNet.IP.To4(), nil
		}
	}

	return nil, fmt.Errorf("no IPv4 address found on interface %s", iface.Name)
}

func htons(v uint16) uint16 {
	return (v << 8) | (v >> 8)
}
