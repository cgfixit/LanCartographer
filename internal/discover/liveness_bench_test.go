package discover

import (
	"context"
	"net/netip"
	"sync"
	"testing"

	"github.com/local/lancartographer/internal/probe"
)

// Benchmarks use a substituted dial and never open a socket. "normal" is the
// shared GUI/CLI port profile; "wide" adds a synthetic list on top of it.
func BenchmarkAlive_FastFail(b *testing.B) {
	normal, err := probe.ParsePorts(probe.DefaultPortsCSV)
	if err != nil {
		b.Fatal(err)
	}
	cases := []struct {
		name  string
		extra []int
	}{
		{name: "normal", extra: normal},
		{name: "wide", extra: benchPorts(10000, 4096)},
	}
	dial := func(context.Context, netip.Addr, int) error { return errNoAnswer }
	arp := func(netip.Addr) bool { return false }
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			lim := probe.NewLimiter(probe.DefaultConcurrency)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Alive(context.Background(), testIP, lim, dial, arp, tc.extra...)
			}
		})
	}
}

func BenchmarkAlive_Cancel(b *testing.B) {
	normal, err := probe.ParsePorts(probe.DefaultPortsCSV)
	if err != nil {
		b.Fatal(err)
	}
	cases := []struct {
		name  string
		extra []int
	}{
		{name: "normal", extra: normal},
		{name: "wide", extra: benchPorts(10000, 4096)},
	}
	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			lim := probe.NewLimiter(probe.DefaultConcurrency)
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				ctx, cancel := context.WithCancel(context.Background())
				started := make(chan struct{})
				var once sync.Once
				dial := func(ctx context.Context, _ netip.Addr, _ int) error {
					once.Do(func() { close(started) })
					<-ctx.Done()
					return errNoAnswer
				}
				done := make(chan struct{})
				go func() {
					Alive(ctx, testIP, lim, dial, func(netip.Addr) bool { return false }, tc.extra...)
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
