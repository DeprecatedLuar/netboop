package enrich

import (
	"context"
	"net"
	"strings"
	"time"
)

// lookupTimeout bounds one reverse-DNS query. An RFC1918 address with no PTR
// record is forwarded upstream and can otherwise stall for seconds.
const lookupTimeout = 300 * time.Millisecond

// The default resolver is used deliberately rather than PreferGo: only it
// consults NSS, which is where names like a machine's own hostname and the
// gateway alias come from. On context expiry a cgo lookup returns but its
// goroutine lingers; that is harmless in a short-lived process.
var resolver = net.DefaultResolver

// Hostname reverse-resolves ip, returning an empty string when there is no
// answer within lookupTimeout.
func Hostname(ctx context.Context, ip string) string {
	ctx, cancel := context.WithTimeout(ctx, lookupTimeout)
	defer cancel()

	names, err := resolver.LookupAddr(ctx, ip)
	if err != nil || len(names) == 0 {
		return ""
	}
	return strings.TrimSuffix(names[0], ".")
}
