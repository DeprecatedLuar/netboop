package network

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"runtime"
	"strings"
)

type ARPEntry struct {
	IP       net.IP
	MAC      string
	Complete bool
}

func GetARPTable() ([]ARPEntry, error) {
	switch runtime.GOOS {
	case "linux":
		return parseLinuxARP()
	case "darwin":
		return parseDarwinARP()
	default:
		return nil, fmt.Errorf("unsupported platform: %s", runtime.GOOS)
	}
}

func parseLinuxARP() ([]ARPEntry, error) {
	file, err := os.Open("/proc/net/arp")
	if err != nil {
		return nil, fmt.Errorf("failed to open /proc/net/arp: %w", err)
	}
	defer file.Close()

	var entries []ARPEntry
	scanner := bufio.NewScanner(file)

	scanner.Scan()

	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		if len(fields) < 4 {
			continue
		}

		ipStr := fields[0]
		macStr := fields[3]

		ip := net.ParseIP(ipStr)
		if ip == nil {
			continue
		}

		complete := macStr != "00:00:00:00:00:00"

		entries = append(entries, ARPEntry{
			IP:       ip,
			MAC:      macStr,
			Complete: complete,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("error reading arp table: %w", err)
	}

	return entries, nil
}

func parseDarwinARP() ([]ARPEntry, error) {
	return nil, fmt.Errorf("macOS ARP parsing not yet implemented")
}
