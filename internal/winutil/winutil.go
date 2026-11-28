// Package winutil wraps the Windows APIs LanCartographer needs: network
// adapter enumeration and process elevation checks.
package winutil

import "net/netip"

// AdapterPrefix records an IPv4 on-link prefix and the adapter's type and
// operational status.
type AdapterPrefix struct {
	Prefix netip.Prefix
	IfType uint32
	Up     bool
}
