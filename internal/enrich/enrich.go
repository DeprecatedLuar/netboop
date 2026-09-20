package enrich

import (
	"context"
	"sync"

	"github.com/DeprecatedLuar/netboop/internal/netscan"
)

// Options selects the optional, costlier enrichment steps.
type Options struct {
	Ports bool
}

// Devices fills in hostname, vendor and (optionally) open ports for every
// device, one goroutine per device. Each step is individually time-bounded, so
// the total cost is roughly the slowest single device.
func Devices(ctx context.Context, devices []netscan.Device, opts Options) {
	var wg sync.WaitGroup

	for i := range devices {
		wg.Add(1)
		go func(d *netscan.Device) {
			defer wg.Done()

			d.Hostname = Hostname(ctx, d.IP)
			d.Vendor = Vendor(d.MAC)
			if opts.Ports {
				d.OpenPorts = OpenPorts(ctx, d.IP, CommonPorts)
			}
		}(&devices[i])
	}

	wg.Wait()
}
