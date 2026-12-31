package scan

import (
	"context"
	"net"
	"net/netip"
	"testing"
	"time"

	"github.com/local/lancartographer/internal/probe"
)

// Windows retries a refused SYN for about two seconds, and Go turns that off
// only for 127.0.0.0/8. Dial this computer's own LAN address, which takes the
// same path as a remote host, at the default liveness timeout.
func TestTCPDialReportsRefusalWithinTimeout(t *testing.T) {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range addrs {
		p, err := netip.ParsePrefix(a.String())
		if err != nil || !p.Addr().Is4() || p.Addr().IsLoopback() || p.Addr().IsLinkLocalUnicast() {
			continue
		}
		l, err := net.Listen("tcp4", netip.AddrPortFrom(p.Addr(), 0).String())
		if err != nil {
			t.Fatal(err)
		}
		port := l.Addr().(*net.TCPAddr).Port
		l.Close()
		start := time.Now()
		err = tcpDial(400*time.Millisecond)(context.Background(), p.Addr(), port)
		if !probe.IsConnectionRefused(err) {
			t.Fatalf("dial of a closed local port = %v after %v, want a refusal", err, time.Since(start))
		}
		return
	}
	t.Skip("no non-loopback IPv4 address")
}
