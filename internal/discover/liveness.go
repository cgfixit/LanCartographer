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

// DialFunc makes one TCP connect attempt to ip:port, returning true on
// success. Implementations must honor ctx cancellation.
type DialFunc func(ctx context.Context, ip netip.Addr, port int) bool

// Alive reports whether ip responds on the LAN. DiscoveryPorts and any
// additional selected ports are deduplicated and dialed concurrently,
// bounded by lim. A dial goroutine starts only after it acquires a slot, so
// a long port list cannot park one goroutine per port. The first successful
// dial ends the probe (foundVia "tcp") and cancels the remaining dials. If
// no port answers, arp is consulted as a fallback (foundVia "arp"). A host
// with no dial success and no ARP entry is reported (false, "").
// Cancellation of the caller's ctx aborts the probe promptly.
func Alive(ctx context.Context, ip netip.Addr, lim *probe.Limiter, dial DialFunc, arp func(netip.Addr) bool, additionalPorts ...int) (alive bool, foundVia string) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	var success atomic.Bool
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
			if dial(ctx, ip, port) {
				success.Store(true)
				cancel() // release dials still blocked in peers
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
	return false, ""
}
