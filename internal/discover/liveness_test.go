package discover

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/local/lancartographer/internal/probe"
)

var testIP = netip.MustParseAddr("192.168.1.42")

// runAlive calls Alive in a goroutine and fails the test if it does not
// return within the timeout.
func runAlive(t *testing.T, ctx context.Context, ip netip.Addr, lim *probe.Limiter, dial DialFunc, arp func(netip.Addr) bool, additional ...int) (bool, string) {
	t.Helper()
	type result struct {
		alive    bool
		foundVia string
	}
	ch := make(chan result, 1)
	go func() {
		a, v := Alive(ctx, ip, lim, dial, arp, additional...)
		ch <- result{a, v}
	}()
	select {
	case r := <-ch:
		return r.alive, r.foundVia
	case <-time.After(2 * time.Second):
		t.Fatal("Alive did not return within 2s")
		return false, ""
	}
}

var errNoAnswer = errors.New("no answer")

func failDial(context.Context, netip.Addr, int) error { return errNoAnswer }

func TestAlive_ARPOnly(t *testing.T) {
	alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(0), failDial, func(netip.Addr) bool { return true })
	if !alive || via != "arp" {
		t.Fatalf("got (%v, %q), want (true, \"arp\")", alive, via)
	}
}

func TestAlive_OneTCPSuccess(t *testing.T) {
	dial := func(_ context.Context, _ netip.Addr, port int) error {
		if port == 445 {
			return nil
		}
		return errNoAnswer
	}
	alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(0), dial, func(netip.Addr) bool { return false })
	if !alive || via != "tcp" {
		t.Fatalf("got (%v, %q), want (true, \"tcp\")", alive, via)
	}
}

func TestAlive_Dead(t *testing.T) {
	alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(0), failDial, func(netip.Addr) bool { return false })
	if alive || via != "" {
		t.Fatalf("got (%v, %q), want (false, \"\")", alive, via)
	}
}

// A refusal proves something answered. ARP keeps priority, and an open port
// wins even when every refusal arrives first.
func TestAlive_Refused(t *testing.T) {
	// The errno differs by platform, so take one from a real loopback refusal.
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l.Close()
	_, refusal := net.Dial("tcp4", l.Addr().String())
	if !probe.IsConnectionRefused(refusal) {
		t.Fatalf("fixture dial = %v, want a refusal", refusal)
	}
	refused := func(context.Context, netip.Addr, int) error { return refusal }
	for _, tc := range []struct {
		name string
		dial DialFunc
		arp  bool
		want string
	}{
		{"all refused", refused, false, "tcp-refused"},
		{"refused with an ARP entry", refused, true, "arp"},
		{"one refused, others silent", func(ctx context.Context, ip netip.Addr, port int) error {
			if port == 22 {
				return refused(ctx, ip, port)
			}
			return errNoAnswer
		}, false, "tcp-refused"},
		{"open after refusals", func(ctx context.Context, ip netip.Addr, port int) error {
			if port == 8443 {
				time.Sleep(20 * time.Millisecond)
				return nil
			}
			return refused(ctx, ip, port)
		}, false, "tcp"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(0), tc.dial, func(netip.Addr) bool { return tc.arp })
			if !alive || via != tc.want {
				t.Fatalf("got (%v, %q), want (true, %q)", alive, via, tc.want)
			}
		})
	}
}

// TestAlive_ShortCircuitsOnSuccess has one fast successful dial while all
// other ports block until their ctx is cancelled. Alive must return promptly
// with ("tcp") and every blocked dial must observe the cancellation.
func TestAlive_ShortCircuitsOnSuccess(t *testing.T) {
	var blockedStarted, sawCancel atomic.Int32
	dial := func(ctx context.Context, _ netip.Addr, port int) error {
		if port == 445 {
			return nil
		}
		blockedStarted.Add(1)
		<-ctx.Done()
		sawCancel.Add(1)
		return errNoAnswer
	}
	start := time.Now()
	alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(0), dial, func(netip.Addr) bool {
		t.Error("arp must not be consulted once tcp succeeded")
		return false
	})
	if !alive || via != "tcp" {
		t.Fatalf("got (%v, %q), want (true, \"tcp\")", alive, via)
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("Alive took %v; should return promptly after first success", d)
	}
	// Every port goroutine that actually started a blocking dial must have
	// been released by the cancellation (no goroutine left parked forever).
	deadline := time.After(2 * time.Second)
	for blockedStarted.Load() != sawCancel.Load() {
		select {
		case <-deadline:
			t.Fatalf("blocked dials never observed cancellation: started=%d cancelled=%d",
				blockedStarted.Load(), sawCancel.Load())
		default:
			time.Sleep(time.Millisecond)
		}
	}
}

// TestAlive_RespectsCallerCancellation cancels the caller's ctx while dials
// are blocked and expects a prompt return reporting not-alive.
func TestAlive_RespectsCallerCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	dial := func(ctx context.Context, _ netip.Addr, _ int) error {
		wg.Add(1)
		defer wg.Done()
		<-ctx.Done()
		return errNoAnswer
	}
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	alive, via := runAlive(t, ctx, testIP, probe.NewLimiter(0), dial, func(netip.Addr) bool {
		t.Error("arp must not be consulted after caller cancellation")
		return false
	})
	if alive || via != "" {
		t.Fatalf("got (%v, %q), want (false, \"\") after cancellation", alive, via)
	}
	wg.Wait() // proves dial goroutines exited; -race catches misuse
}

func TestAlive_AllPortsProbed(t *testing.T) {
	var mu sync.Mutex
	seen := map[int]bool{}
	dial := func(_ context.Context, _ netip.Addr, port int) error {
		mu.Lock()
		seen[port] = true
		mu.Unlock()
		return errNoAnswer
	}
	runAlive(t, context.Background(), testIP, probe.NewLimiter(0), dial, func(netip.Addr) bool { return false })
	mu.Lock()
	defer mu.Unlock()
	for _, p := range DiscoveryPorts {
		if !seen[p] {
			t.Errorf("port %d was never dialed", p)
		}
	}
}

func TestAlive_SelectedPortsDeduplicated(t *testing.T) {
	var mu sync.Mutex
	calls := map[int]int{}
	dial := func(_ context.Context, _ netip.Addr, port int) error {
		mu.Lock()
		calls[port]++
		mu.Unlock()
		return errNoAnswer
	}
	Alive(context.Background(), testIP, probe.NewLimiter(2), dial, func(netip.Addr) bool { return false }, 50001, 50001, 445)
	if calls[50001] != 1 {
		t.Fatalf("selected port dialed %d times, want 1", calls[50001])
	}
	for _, port := range DiscoveryPorts {
		if calls[port] != 1 {
			t.Errorf("discovery port %d dialed %d times, want 1", port, calls[port])
		}
	}
}

// TestAlive_FirstSuccessReleasesTheBudget dials only the first discovery
// port when that dial succeeds and the budget is one slot. Later ports must
// not start.
func TestAlive_FirstSuccessReleasesTheBudget(t *testing.T) {
	var dialed atomic.Int32
	dial := func(_ context.Context, _ netip.Addr, port int) error {
		dialed.Add(1)
		if port == 445 {
			return nil
		}
		return errNoAnswer
	}
	alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(1), dial, func(netip.Addr) bool {
		t.Error("arp must not be consulted once tcp succeeded")
		return false
	})
	if !alive || via != "tcp" {
		t.Fatalf("got (%v, %q), want (true, \"tcp\")", alive, via)
	}
	if got := dialed.Load(); got != 1 {
		t.Fatalf("dialed %d ports, want 1", got)
	}
}

// TestAlive_CompletesEveryPortUnderSmallBudget is a fast substituted dial
// over a list larger than the budget. Every unique port is still dialed once.
func TestAlive_CompletesEveryPortUnderSmallBudget(t *testing.T) {
	const extraN = 300
	extra := benchPorts(20000, extraN)
	var mu sync.Mutex
	calls := map[int]int{}
	dial := func(_ context.Context, _ netip.Addr, port int) error {
		mu.Lock()
		calls[port]++
		mu.Unlock()
		return errNoAnswer
	}
	alive, via := runAlive(t, context.Background(), testIP, probe.NewLimiter(1), dial, func(netip.Addr) bool { return false }, extra...)
	if alive || via != "" {
		t.Fatalf("got (%v, %q), want (false, \"\")", alive, via)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, port := range DiscoveryPorts {
		if calls[port] != 1 {
			t.Errorf("discovery port %d dialed %d times, want 1", port, calls[port])
		}
	}
	for _, port := range extra {
		if calls[port] != 1 {
			t.Errorf("port %d dialed %d times, want 1", port, calls[port])
		}
	}
	if len(calls) != len(DiscoveryPorts)+extraN {
		t.Errorf("dialed %d unique ports, want %d", len(calls), len(DiscoveryPorts)+extraN)
	}
}

// TestAlive_PendingGoroutinesIndependentOfPortCount blocks substituted dials
// after they acquire a slot. Peak dials stay on the limiter, and goroutine
// growth does not track the port list. Cancel drains the in-flight dials.
func TestAlive_PendingGoroutinesIndependentOfPortCount(t *testing.T) {
	const limit = 4
	growths := make([]int, 0, 2)
	for _, n := range []int{48, 2048} {
		t.Run(fmt.Sprintf("ports=%d", n), func(t *testing.T) {
			growth := aliveBlockedGrowth(t, limit, n)
			growths = append(growths, growth)
			t.Logf("ports=%d limit=%d goroutine_growth=%d", n, limit, growth)
		})
	}
	if len(growths) == 2 && growths[0] > 0 && abs(growths[0]-growths[1]) > 2 {
		t.Fatalf("goroutine growth scaled with the port list: %d vs %d", growths[0], growths[1])
	}
}

func aliveBlockedGrowth(t *testing.T, limit, extraN int) int {
	t.Helper()
	lim := probe.NewLimiter(limit)
	var current, peak atomic.Int32
	started := make(chan struct{}, limit+8)
	release := make(chan struct{})
	defer close(release)
	dial := func(ctx context.Context, _ netip.Addr, _ int) error {
		c := current.Add(1)
		for {
			p := peak.Load()
			if c <= p || peak.CompareAndSwap(p, c) {
				break
			}
		}
		started <- struct{}{}
		select {
		case <-ctx.Done():
		case <-release:
		}
		current.Add(-1)
		return errNoAnswer
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	base := runtime.NumGoroutine()
	done := make(chan struct {
		alive bool
		via   string
	}, 1)
	go func() {
		alive, via := Alive(ctx, testIP, lim, dial, func(netip.Addr) bool { return false }, benchPorts(20000, extraN)...)
		done <- struct {
			alive bool
			via   string
		}{alive, via}
	}()
	for i := 0; i < limit; i++ {
		select {
		case <-started:
		case <-time.After(2 * time.Second):
			t.Fatalf("dial budget not saturated: %d/%d", i, limit)
		}
	}
	time.Sleep(50 * time.Millisecond)
	if extra := len(started); extra != 0 {
		t.Fatalf("%d dials started beyond the budget of %d", extra, limit)
	}
	if got := peak.Load(); got != int32(limit) {
		t.Fatalf("peak active dials = %d, want %d", got, limit)
	}
	growth := runtime.NumGoroutine() - base
	if growth > limit+4 {
		t.Fatalf("goroutine growth %d with %d ports, limit %d", growth, extraN, limit)
	}
	cancel()
	select {
	case r := <-done:
		if r.alive || r.via != "" {
			t.Fatalf("got (%v, %q) after cancel, want (false, \"\")", r.alive, r.via)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Alive did not return within 2s of cancel")
	}
	waitNoGoroutineLeak(t, base)
	return growth
}

// TestAlive_FullBudgetSpawnsNoPortGoroutines holds the only dial slot, then
// starts liveness against a long substituted-dial list. Goroutine growth stays
// at the caller. Cancel returns without a dial or an ARP lookup.
func TestAlive_FullBudgetSpawnsNoPortGoroutines(t *testing.T) {
	lim := probe.NewLimiter(1)
	release := make(chan struct{})
	held := make(chan struct{})
	holderDone := make(chan struct{})
	go func() {
		defer close(holderDone)
		_ = lim.Do(context.Background(), func() {
			close(held)
			<-release
		})
	}()
	<-held
	defer func() {
		close(release)
		<-holderDone
	}()

	const n = 1000
	var dials atomic.Int32
	var arp atomic.Int32
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	base := runtime.NumGoroutine()
	done := make(chan struct{}, 1)
	go func() {
		Alive(ctx, testIP, lim, func(context.Context, netip.Addr, int) error {
			dials.Add(1)
			return errNoAnswer
		}, func(netip.Addr) bool {
			arp.Add(1)
			return false
		}, benchPorts(20000, n)...)
		done <- struct{}{}
	}()

	growth := waitCallerBlocked(t, base, n)
	t.Logf("held slot, ports=%d goroutine_growth=%d", n, growth)
	if dials.Load() != 0 {
		t.Fatalf("dial ran %d times while the only slot was held", dials.Load())
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Alive did not return within 2s of cancel")
	}
	if dials.Load() != 0 || arp.Load() != 0 {
		t.Fatalf("after cancel dials=%d arp=%d, want 0", dials.Load(), arp.Load())
	}
	waitNoGoroutineLeak(t, base)
}

func waitCallerBlocked(t *testing.T, base, ports int) int {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	var growth int
	for {
		growth = runtime.NumGoroutine() - base
		if growth > 4 {
			t.Fatalf("goroutine growth %d with %d ports behind a full dial budget", growth, ports)
		}
		if growth >= 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("caller did not block: goroutine growth %d", growth)
		}
		time.Sleep(time.Millisecond)
	}
	time.Sleep(50 * time.Millisecond)
	growth = runtime.NumGoroutine() - base
	if growth > 4 {
		t.Fatalf("goroutine growth %d with %d ports behind a full dial budget", growth, ports)
	}
	return growth
}

func waitNoGoroutineLeak(t *testing.T, base int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if runtime.NumGoroutine() <= base+2 {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("goroutine leak: baseline %d, now %d", base, runtime.NumGoroutine())
		}
		time.Sleep(time.Millisecond)
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
