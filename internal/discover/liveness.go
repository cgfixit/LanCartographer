package discover

import (
	"context"
	"net/netip"
	"sync"
	"sync/atomic"

	"github.com/local/lancartographer/internal/probe"
)

// DiscoveryPorts are the TCP ports probed to decide whether a host is
// alive. The set favors services common on Windows LANs (SMB, RDP, WinRM,
// web admin) plus SSH, ordered by expected hit rate.
var DiscoveryPorts = []int{445, 80, 443, 135, 139, 22, 3389, 8080, 8443}

// DialFunc makes one TCP connect attempt to ip:port, returning nil on success
// and the dial error otherwise. Implementations must honor ctx cancellation.
type DialFunc func(ctx context.Context, ip netip.Addr, port int) error

// Alive reports whether ip responds on the LAN. DiscoveryPorts and any
// additional selected ports are deduplicated and dialed concurrently,
// bounded by lim. A dial goroutine starts only after it acquires a slot, so
// a long port list cannot park one goroutine per port. The first successful
// dial ends the probe (foundVia "tcp") and cancels the remaining dials. If
// no port accepts, arp is consulted as a fallback (foundVia "arp"). Without an
// ARP entry, a refused dial still means something answered for ip (foundVia
// "tcp-refused"); a firewall can send that refusal too. A refusal does not end
// the probe early, so foundVia does not depend on which port replies first.
// A host with none of these is reported (false, "").
// Cancellation of the caller's ctx aborts the probe promptly.
func Alive(ctx context.Context, ip netip.Addr, lim *probe.Limiter, dial DialFunc, arp func(netip.Addr) bool, additionalPorts ...int) (alive bool, foundVia string) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var success, refused atomic.Bool
	var wg sync.WaitGroup
	ports := append([]int(nil), DiscoveryPorts...)
	ports = append(ports, additionalPorts...)
	seen := make(map[int]bool, len(ports))
	for _, port := range ports {
		if seen[port] {
			continue
		}
		seen[port] = true
		if success.Load() || ctx.Err() != nil {
			break
		}
		port := port
		if err := lim.Go(ctx, &wg, func() {
			if success.Load() || ctx.Err() != nil {
				return
			}
			if err := dial(ctx, ip, port); err == nil {
				success.Store(true)
				cancel() // release dials still blocked in peers
			} else if probe.IsConnectionRefused(err) {
				refused.Store(true)
			}
		}); err != nil {
			break
		}
	}
	wg.Wait()

	if success.Load() {
		return true, "tcp"
	}
	if ctx.Err() == nil && arp(ip) {
		return true, "arp"
	}
	if ctx.Err() == nil && refused.Load() {
		return true, "tcp-refused"
	}
	return false, ""
}
