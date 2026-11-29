package probe

import (
	"context"
	"net"
	"net/netip"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/local/lancartographer/internal/model"
)

// Benchmarks substitute connectPort and never open a socket. "normal" is
// DefaultPortsCSV; "wide" is a 4096-port synthetic list.
func BenchmarkScanHost_FastFail(b *testing.B) {
	orig := connectPort
	b.Cleanup(func() { connectPort = orig })
	connectPort = func(context.Context, netip.Addr, int, time.Duration) (net.Conn, error) {
		return nil, syscall.ECONNREFUSED
	}
	normal, err := ParsePorts(DefaultPortsCSV)
	if err != nil {
		b.Fatal(err)
	}
	cases := []struct {
		name  string
		ports []int
	}{
		{name: "normal", ports: normal},
		{name: "wide", ports: benchPorts(10000, 4096)},
	}
	ip := netip.MustParseAddr("192.0.2.10")
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			opts := Options{Ports: tc.ports, ProbeTimeout: 800 * time.Millisecond, Concurrency: DefaultConcurrency}
			lim := NewLimiter(DefaultConcurrency)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ScanHost(context.Background(), ip, opts, lim, func(model.Port) {})
			}
		})
	}
}

func BenchmarkScanHost_Cancel(b *testing.B) {
	orig := connectPort
	b.Cleanup(func() { connectPort = orig })
	normal, err := ParsePorts(DefaultPortsCSV)
	if err != nil {
		b.Fatal(err)
	}
	cases := []struct {
		name  string
		ports []int
	}{
		{name: "normal", ports: normal},
		{name: "wide", ports: benchPorts(10000, 4096)},
	}
	ip := netip.MustParseAddr("192.0.2.10")
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			opts := Options{Ports: tc.ports, ProbeTimeout: 800 * time.Millisecond, Concurrency: DefaultConcurrency}
			lim := NewLimiter(DefaultConcurrency)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ctx, cancel := context.WithCancel(context.Background())
				started := make(chan struct{})
				var once sync.Once
				connectPort = func(ctx context.Context, _ netip.Addr, _ int, _ time.Duration) (net.Conn, error) {
					once.Do(func() { close(started) })
					<-ctx.Done()
					return nil, ctx.Err()
				}
				done := make(chan struct{})
				go func() {
					ScanHost(ctx, ip, opts, lim, func(model.Port) {})
					close(done)
				}()
				<-started
				cancel()
				<-done
			}
		})
	}
}

func benchPorts(start, n int) []int {
	ports := make([]int, n)
	for i := range ports {
		ports[i] = start + i
	}
	return ports
}
