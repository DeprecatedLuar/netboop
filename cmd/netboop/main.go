package main

import (
	"fmt"
	"net"
	"os"
	"sync"

	"github.com/DeprecatedLuar/netboop/internal/commands"
	"github.com/DeprecatedLuar/netboop/internal/network"
	"github.com/DeprecatedLuar/netboop/pkg/display"
	"github.com/DeprecatedLuar/netboop/pkg/logging"
	"github.com/jackpal/gateway"
)

var globalConfig *commands.Config

func main() {
	globalConfig = commands.ParseFlags()
	logging.SetDebug(globalConfig.Debug)
	logging.SetLog(globalConfig.Log)

	stopBooping := make(chan struct{})
	display.StartBooping(stopBooping)

	gatewayIP, err := detectGateway()
	if err != nil {
		close(stopBooping)
		fmt.Fprintf(os.Stderr, "Error detecting gateway: %v\n", err)
		os.Exit(1)
	}

	devices, err := scanNetwork(gatewayIP)
	if err != nil {
		close(stopBooping)
		fmt.Fprintf(os.Stderr, "Error scanning network: %v\n", err)
		os.Exit(1)
	}

	localIP, _ := network.GetLocalIP()
	localHostname := network.GetLocalHostname()
	if localIP != "" {
		alreadyScanned := false
		for _, device := range devices {
			if device.IP == localIP {
				alreadyScanned = true
				break
			}
		}

		if !alreadyScanned {
			localDevice := Device{
				IP:       localIP,
				Hostname: localHostname,
				Quality:  display.QualityComplete,
				Sources:  []string{"localhost"},
			}
			localDevice.OpenPorts = network.ScanPorts(localIP, network.CommonPorts)
			devices = append(devices, localDevice)
		}
	}

	close(stopBooping)

	if len(devices) == 0 {
		display.StopBooping(0)
		fmt.Println("No devices found.")
	} else {
		display.StopBooping(len(devices))
		for _, device := range devices {
			if len(device.Sources) > 0 {
				logging.Debug("[%s] Found by: %v | Hostname=%s | Vendor=%s | Ports=%v",
					device.IP, device.Sources, device.Hostname, device.Vendor, device.OpenPorts)
			}

			displayName := device.Hostname
			if displayName == "" && device.Vendor != "" {
				displayName = fmt.Sprintf("(%s)", device.Vendor)
			}

			output := display.DeviceOutput{
				IP:          device.IP,
				Hostname:    displayName,
				OpenPorts:   device.OpenPorts,
				Quality:     device.Quality,
				IsGateway:   device.IP == gatewayIP,
				IsLocalHost: device.IP == localIP,
			}
			display.PrintDevice(output)
		}
	}
}

func detectGateway() (string, error) {
	ip, err := gateway.DiscoverGateway()
	if err != nil {
		return "", fmt.Errorf("failed to discover gateway: %w", err)
	}
	return ip.String(), nil
}

func scanNetwork(gatewayIP string) ([]Device, error) {
	_, subnet, err := net.ParseCIDR(gatewayIP + network.DefaultSubnetMask)
	if err != nil {
		return nil, fmt.Errorf("failed to parse subnet: %w", err)
	}

	registry := make(map[string]*Device)

	scanMethod, _ := network.DetectScanMethod()
	isPrivileged := (scanMethod == network.ScanMethodARP)

	if isPrivileged {
		logging.Info("Running ARP scan...")
		arpHosts, err := network.ScanSubnet(subnet, network.ScanMethodARP)
		if err != nil {
			return nil, fmt.Errorf("ARP scan failed: %w", err)
		}

		logging.Debug("ARP discovered %d hosts", len(arpHosts))
		for _, h := range arpHosts {
			ip := h.IP.String()
			registry[ip] = &Device{
				IP:      ip,
				MAC:     h.MAC,
				Quality: display.QualityComplete,
				Sources: []string{"ARP"},
			}
			logging.Debug("  [ARP] %s -> %s", ip, h.MAC)
		}
	}

	if !globalConfig.Fast {
		logging.Info("Running TCP sweep...")
		tcpHosts, err := network.ScanSubnet(subnet, network.ScanMethodTCP)
		if err != nil {
			return nil, fmt.Errorf("TCP sweep failed: %w", err)
		}

		logging.Debug("TCP discovered %d hosts", len(tcpHosts))
		for _, h := range tcpHosts {
			ip := h.IP.String()
			if existing, found := registry[ip]; found {
				existing.Sources = append(existing.Sources, "TCP")
				logging.Debug("  [TCP] %s (already in registry)", ip)
			} else {
				registry[ip] = &Device{
					IP:      ip,
					MAC:     "",
					Quality: display.QualityIncomplete,
					Sources: []string{"TCP"},
				}
				logging.Debug("  [TCP] %s (new)", ip)
			}
		}

		if isPrivileged {
			logging.Info("Running ICMP ping sweep...")
			icmpHosts, err := network.ScanSubnet(subnet, network.ScanMethodICMP)
			if err != nil {
				logging.Debug("ICMP scan failed: %v", err)
			} else {
				logging.Debug("ICMP discovered %d hosts", len(icmpHosts))
				for _, h := range icmpHosts {
					ip := h.IP.String()
					if existing, found := registry[ip]; found {
						existing.Sources = append(existing.Sources, "ICMP")
						logging.Debug("  [ICMP] %s (already in registry)", ip)
					} else {
						registry[ip] = &Device{
							IP:      ip,
							MAC:     "",
							Quality: display.QualityIncomplete,
							Sources: []string{"ICMP"},
						}
						logging.Debug("  [ICMP] %s (new)", ip)
					}
				}
			}
		}
	}

	arpTable, _ := network.GetARPTable()

	for _, entry := range arpTable {
		if !entry.Complete {
			continue
		}

		ip := entry.IP.String()
		_, subnetCheck, _ := net.ParseCIDR(gatewayIP + network.DefaultSubnetMask)
		if subnetCheck != nil && !subnetCheck.Contains(entry.IP) {
			continue
		}

		if device, found := registry[ip]; found {
			if device.MAC == "" {
				device.MAC = entry.MAC
				device.Quality = display.QualityComplete
				device.Sources = append(device.Sources, "ARP-table")
				logging.Debug("  [ARP-table] %s -> %s (enriched)", ip, entry.MAC)
			}
		} else {
			registry[ip] = &Device{
				IP:      ip,
				MAC:     entry.MAC,
				Quality: display.QualityComplete,
				Sources: []string{"ARP-table"},
			}
			logging.Debug("  [ARP-table] %s -> %s (new)", ip, entry.MAC)
		}
	}

	logging.Debug("Total unique hosts: %d", len(registry))

	var wg sync.WaitGroup
	sem := make(chan struct{}, network.ConcurrencyDeviceEnrichment)

	for _, device := range registry {
		wg.Add(1)
		go func(d *Device) {
			defer wg.Done()

			sem <- struct{}{}
			defer func() { <-sem }()

			d.Hostname = network.LookupHostname(d.IP)
			d.Vendor = network.LookupVendor(d.MAC)
			d.OpenPorts = network.ScanPorts(d.IP, network.CommonPorts)
		}(device)
	}

	wg.Wait()

	devices := make([]Device, 0, len(registry))
	for _, device := range registry {
		if globalConfig.All || device.Hostname != "" || device.Vendor != "" || len(device.OpenPorts) > 0 {
			devices = append(devices, *device)
		} else {
			logging.Debug("  [FILTERED] %s (no hostname, vendor, or ports)", device.IP)
		}
	}

	return devices, nil
}

type Device struct {
	IP        string
	MAC       string
	Hostname  string
	Vendor    string
	OpenPorts []int
	Quality   display.ScanQuality
	Sources   []string
}
