package netscan

import (
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/DeprecatedLuar/netboop/pkg/logging"
)

const (
	// discardPort is the reserved UDP discard service. Nothing needs to listen:
	// the kernel must resolve the target's MAC via ARP before it can emit the
	// datagram, and that resolution is the whole point.
	discardPort = 9

	// primePacing spaces sends out so a busy wireless link is not hit with a
	// single broadcast burst. Measured: 254 sends take ~0.29s at this rate.
	primePacing = 1 * time.Millisecond

	// settleWindow is how long ARP gets to resolve after the last send. Live
	// hosts resolve in well under 300ms; the first kernel retransmit is at 1s.
	settleWindow = 1200 * time.Millisecond
)

// Prime makes the kernel ARP every host in the target subnet by sending each a
// UDP datagram, then waits for resolution to settle.
//
// Each target gets its own socket. Sharing one loses packets: every unresolved
// destination pins its queued datagram against the socket's send buffer, and a
// shared buffer fills after ~220 of 254 targets (EAGAIN).
func Prime(t *Target) error {
	targets := hostIPs(t.Subnet)

	conns := make([]*net.UDPConn, 0, len(targets))
	defer func() {
		for _, c := range conns {
			c.Close()
		}
	}()

	var failures []error
	for _, ip := range targets {
		conn, err := net.DialUDP("udp4", nil, &net.UDPAddr{IP: ip, Port: discardPort})
		if err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", ip, err))
			continue
		}
		conns = append(conns, conn)

		if _, err := conn.Write([]byte{0}); err != nil {
			failures = append(failures, fmt.Errorf("%s: %w", ip, err))
		}
		time.Sleep(primePacing)
	}

	time.Sleep(settleWindow)

	return reportFailures(len(targets), failures)
}

// reportFailures decides what probe failures mean. Some are routine (a host that
// just left), so partial failure is surfaced but not fatal; if nothing could be
// sent at all the scan has no meaning and must abort.
func reportFailures(total int, failures []error) error {
	if len(failures) == 0 {
		return nil
	}
	if len(failures) == total {
		return fmt.Errorf("every probe failed, first error: %w", failures[0])
	}

	logging.Error("%d of %d probes failed: %v", len(failures), total, errors.Join(failures...))
	return nil
}
