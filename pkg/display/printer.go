package display

import (
	"fmt"
	"time"
)

const (
	Reset      = "\033[0m"
	Red        = "\033[31m"
	Yellow     = "\033[33m"
	Blue       = "\033[34m"
	Grey       = "\033[90m"
	White      = "\033[97m"
	Cyan       = "\033[36m"
	DarkPurple = "\033[38;5;60m"
	Purple     = "\033[35m"
)

// DeviceOutput is one row of the device listing. Cached marks a neighbour the
// kernel has not recently re-verified, which is drawn dimmer.
type DeviceOutput struct {
	IP          string
	Hostname    string
	OpenPorts   []int
	Cached      bool
	IsGateway   bool
	IsLocalHost bool
}

func PrintDevice(d DeviceOutput) {
	ipColor := DarkPurple
	hostnameColor := White
	portsColor := Purple

	if d.IsGateway {
		ipColor = Yellow
		hostnameColor = Yellow
		portsColor = Yellow
	} else if d.IsLocalHost {
		ipColor = Blue
		hostnameColor = Blue
		portsColor = Blue
	} else if d.Cached {
		hostnameColor = DarkPurple
	}

	displayName := d.Hostname
	if displayName == "" {
		displayName = "-"
	}

	isVendor := len(displayName) > 0 && displayName[0] == '('
	if isVendor && !d.IsGateway && !d.IsLocalHost {
		if d.Cached {
			hostnameColor = DarkPurple
		} else {
			hostnameColor = Cyan
		}
	}

	if len(d.OpenPorts) > 0 {
		portsStr := fmt.Sprintf("%s%v%s", portsColor, d.OpenPorts, Reset)
		fmt.Printf("%s%-15s%s %s%-25s%s %s\n",
			ipColor, d.IP, Reset,
			hostnameColor, displayName, Reset,
			portsStr)
	} else {
		fmt.Printf("%s%-15s%s %s%-25s%s\n",
			ipColor, d.IP, Reset,
			hostnameColor, displayName, Reset)
	}
}

func StartBooping(stop chan struct{}) {
	dots := []string{"", ".", "..", "..."}
	i := 0

	go func() {
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				fmt.Printf("\r%sBooping%s%s", Purple, dots[i%4], Reset)
				i++
			}
		}
	}()
}

func StopBooping(deviceCount int) {
	fmt.Printf("\r\033[K%sBooped %s%d%s devices%s\n\n", Purple, Red, deviceCount, Purple, Reset)
}
