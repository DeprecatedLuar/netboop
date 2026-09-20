package enrich

import "github.com/endobit/oui"

// Vendor returns the manufacturer registered for mac's OUI prefix, or an empty
// string if it is unknown. The database is compiled in; no network is used.
func Vendor(mac string) string {
	return oui.Vendor(mac)
}
