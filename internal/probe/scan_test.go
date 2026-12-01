package probe

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/local/lancartographer/internal/model"
)

// httpFixture starts a listener on an ephemeral 127.0.0.1 port that answers
// every connection with a minimal HTTP/1.0 response, and returns the port.
// Ephemeral ports fall outside classifyPort's table, so an open fixture
// exercises the unknown-to-Web HTTP promotion.
func httpFixture(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 512)
				c.SetDeadline(time.Now().Add(2 * time.Second))
				if _, err := c.Read(buf); err != nil {
					return
				}
				fmt.Fprintf(c, "HTTP/1.0 200 OK\r\nContent-Length: 0\r\n\r\n")
			}(conn)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

// closedPort returns a loopback port that is guaranteed closed: we bind it,
// learn the port, then release it before returning.
func closedPort(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	port := ln.Addr().(*net.TCPAddr).Port
	if err := ln.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	return port
}

func collect(t *testing.T, ctx context.Context, ip netip.Addr, opts Options) []model.Port {
	t.Helper()
	var mu sync.Mutex
	var got []model.Port
	ScanHost(ctx, ip, opts, NewLimiter(opts.Concurrency), func(p model.Port) {
		mu.Lock()
		got = append(got, p)
		mu.Unlock()
	})
	return got
}

func TestScanHost_OpenWebPort(t *testing.T) {
	port := httpFixture(t)
	opts := Options{
		Ports:        []int{port},
		DialTimeout:  400 * time.Millisecond,
		ProbeTimeout: 800 * time.Millisecond,
		Concurrency:  8,
	}
	got := collect(t, context.Background(), netip.MustParseAddr("127.0.0.1"), opts)
	if len(got) != 1 {
		t.Fatalf("emitted %d ports, want 1", len(got))
	}
	want := model.Port{Number: port, State: model.PortOpen, Service: "Web", Title: ""}
	if got[0] != want {
		t.Fatalf("got %+v, want %+v", got[0], want)
	}
}

func TestScanHost_ClosedPort(t *testing.T) {
	port := closedPort(t)
	opts := Options{
		Ports:        []int{port},
		DialTimeout:  400 * time.Millisecond,
		ProbeTimeout: 800 * time.Millisecond,
		Concurrency:  8,
	}
	got := collect(t, context.Background(), netip.MustParseAddr("127.0.0.1"), opts)
	if len(got) != 1 {
		t.Fatalf("emitted %d ports, want 1", len(got))
	}
	if got[0].Number != port || got[0].State != model.PortClosed {
		t.Fatalf("got %+v, want {%d closed ...}", got[0], port)
	}
}

func TestScanPort_ExpiredDeadline(t *testing.T) {
	ctx, cancel := context.WithDeadline(context.Background(), time.Now().Add(-time.Second))
	defer cancel()
	got := scanPort(ctx, netip.MustParseAddr("127.0.0.1"), 8080, Options{ProbeTimeout: time.Second})
	if got.State != model.PortTimeout {
		t.Fatalf("got %+v, want state timeout", got)
	}
}

func TestDialFailureState(t *testing.T) {
	for _, err := range []error{syscall.EMFILE, syscall.ENETUNREACH} {
		dialErr := &net.OpError{Op: "dial", Net: "tcp", Err: &os.SyscallError{Syscall: "connect", Err: err}}
		if got := dialFailureState(dialErr); got != model.PortUnconfirmed {
			t.Errorf("%v = %q, want unconfirmed", dialErr, got)
		}
	}
	if got := dialFailureState(context.Canceled); got != model.PortTimeout {
		t.Errorf("canceled dial = %q, want timeout", got)
	}
}

func TestScanHost_RepeatedParsedPortDialsOnce(t *testing.T) {
	ports, err := ParsePorts("8080,8080")
	if err != nil {
		t.Fatal(err)
	}
	orig := connectPort
	t.Cleanup(func() { connectPort = orig })
	var dials atomic.Int32
	connectPort = func(context.Context, netip.Addr, int, time.Duration) (net.Conn, error) {
		dials.Add(1)
		return nil, errSubstitutedDial
	}
	opts := Options{Ports: ports, ProbeTimeout: time.Second, Concurrency: 2}
	got := collect(t, context.Background(), netip.MustParseAddr("192.0.2.10"), opts)
	if dials.Load() != 1 || len(got) != 1 || got[0].Number != 8080 {
		t.Fatalf("dials=%d observations=%+v, want one dial of 8080", dials.Load(), got)
	}
}

func TestScanHost_RecordsCompletedObservations(t *testing.T) {
	orig := connectPort
	t.Cleanup(func() { connectPort = orig })
	var mu sync.Mutex
	calls := map[int]int{}
	connectPort = func(_ context.Context, _ netip.Addr, port int, _ time.Duration) (net.Conn, error) {
		mu.Lock()
		calls[port]++
		mu.Unlock()
		return nil, errSubstitutedDial
	}
	ports := []int{80, 80, 443, 22}
	opts := Options{Ports: ports, ProbeTimeout: time.Second, Concurrency: 1}
	got := collect(t, context.Background(), netip.MustParseAddr("192.0.2.10"), opts)
	if len(got) != len(ports) {
		t.Fatalf("emitted %d ports, want %d (%+v)", len(got), len(ports), got)
	}
	seen := map[int]int{}
	for _, p := range got {
		if p.State != model.PortUnconfirmed {
			t.Errorf("port %d state %q, want %q", p.Number, p.State, model.PortUnconfirmed)
		}
		seen[p.Number]++
	}
	if seen[80] != 2 || seen[443] != 1 || seen[22] != 1 {
		t.Fatalf("observations = %v, want 80 twice and 443, 22 once", seen)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls[80] != 2 || calls[443] != 1 || calls[22] != 1 {
		t.Fatalf("dials = %v", calls)
	}
}

func TestScanHost_WideListCompletesUnderSmallBudget(t *testing.T) {
	orig := connectPort
	t.Cleanup(func() { connectPort = orig })
	const n = 400
	ports := benchPorts(10000, n)
	var mu sync.Mutex
	calls := map[int]int{}
	connectPort = func(_ context.Context, _ netip.Addr, port int, _ time.Duration) (net.Conn, error) {
		mu.Lock()
		calls[port]++
		mu.Unlock()
		return nil, errSubstitutedDial
	}
	opts := Options{Ports: ports, ProbeTimeout: time.Second}
	var got []model.Port
	ScanHost(context.Background(), netip.MustParseAddr("192.0.2.10"), opts, NewLimiter(1), func(p model.Port) {
		mu.Lock()
		got = append(got, p)
		mu.Unlock()
	})
	if len(got) != n {
		t.Fatalf("emitted %d ports, want %d", len(got), n)
	}
	mu.Lock()
	defer mu.Unlock()
	for _, port := range ports {
		if calls[port] != 1 {
			t.Fatalf("port %d dialed %d times", port, calls[port])
		}
	}
}

func TestScanHost_PendingGoroutinesIndependentOfPortCount(t *testing.T) {
	orig := connectPort
	t.Cleanup(func() { connectPort = orig })
	const limit = 4
	var growths []int
	for _, n := range []int{48, 2048} {
		t.Run(fmt.Sprintf("ports=%d", n), func(t *testing.T) {
			growth := scanBlockedGrowth(t, limit, n)
			growths = append(growths, growth)
			t.Logf("ports=%d limit=%d goroutine_growth=%d", n, limit, growth)
		})
	}
	if len(growths) == 2 && abs(growths[0]-growths[1]) > 2 {
		t.Fatalf("goroutine growth scaled with the port list: %d vs %d", growths[0], growths[1])
	}
}

func TestScanHost_CancelDrainsInFlightAndSkipsTheRest(t *testing.T) {
	orig := connectPort
	t.Cleanup(func() { connectPort = orig })
	const limit = 2
	const n = 500
	var current, peak atomic.Int32
	started := make(chan int, limit+8)
	connectPort = func(ctx context.Context, _ netip.Addr, port int, _ time.Duration) (net.Conn, error) {
		c := current.Add(1)
		for {
			p := peak.Load()
			if c <= p || peak.CompareAndSwap(p, c) {
				break
			}
		}
		started <- port
		<-ctx.Done()
		current.Add(-1)
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	base := runtime.NumGoroutine()
	done := make(chan []model.Port, 1)
	go func() {
		var mu sync.Mutex
		var got []model.Port
		ScanHost(ctx, netip.MustParseAddr("192.0.2.10"), Options{Ports: benchPorts(10000, n), ProbeTimeout: time.Second}, NewLimiter(limit), func(p model.Port) {
			mu.Lock()
			got = append(got, p)
			mu.Unlock()
		})
		done <- got
	}()
	inFlight := make([]int, 0, limit)
	for len(inFlight) < limit {
		select {
		case port := <-started:
			inFlight = append(inFlight, port)
		case <-time.After(2 * time.Second):
			t.Fatalf("dial budget not saturated: %d/%d", len(inFlight), limit)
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
	t.Logf("ports=%d limit=%d goroutine_growth=%d", n, limit, growth)
	if growth > limit+4 {
		t.Fatalf("goroutine growth %d with %d ports", growth, n)
	}
	cancel()
	select {
	case got := <-done:
		if len(got) != limit {
			t.Fatalf("emitted %d ports, want the %d in-flight observations", len(got), limit)
		}
		want := map[int]bool{}
		for _, port := range inFlight {
			want[port] = true
		}
		for _, p := range got {
			if p.State != model.PortTimeout || !want[p.Number] {
				t.Errorf("in-flight observation %+v, want timeout on %v", p, inFlight)
			}
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ScanHost did not return within 2s of cancel")
	}
	waitNoGoroutineLeak(t, base)
}

func TestScanHost_FullBudgetSpawnsNoPortGoroutines(t *testing.T) {
	orig := connectPort
	t.Cleanup(func() { connectPort = orig })
	var dials atomic.Int32
	connectPort = func(context.Context, netip.Addr, int, time.Duration) (net.Conn, error) {
		dials.Add(1)
		return nil, errSubstitutedDial
	}
	lim := NewLimiter(1)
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
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	base := runtime.NumGoroutine()
	done := make(chan []model.Port, 1)
	go func() {
		var mu sync.Mutex
		var got []model.Port
		ScanHost(ctx, netip.MustParseAddr("192.0.2.10"), Options{Ports: benchPorts(10000, n), ProbeTimeout: time.Second}, lim, func(p model.Port) {
			mu.Lock()
			got = append(got, p)
			mu.Unlock()
		})
		done <- got
	}()
	growth := waitCallerBlocked(t, base, n)
	t.Logf("held slot, ports=%d goroutine_growth=%d", n, growth)
	if dials.Load() != 0 {
		t.Fatalf("dial ran %d times while the only slot was held", dials.Load())
	}
	cancel()
	select {
	case got := <-done:
		if len(got) != 0 || dials.Load() != 0 {
			t.Fatalf("after cancel emitted %d dials %d, want 0", len(got), dials.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("ScanHost did not return within 2s of cancel")
	}
	waitNoGoroutineLeak(t, base)
}

func scanBlockedGrowth(t *testing.T, limit, n int) int {
	t.Helper()
	var current, peak atomic.Int32
	started := make(chan struct{}, limit+8)
	connectPort = func(ctx context.Context, _ netip.Addr, _ int, _ time.Duration) (net.Conn, error) {
		c := current.Add(1)
		for {
			p := peak.Load()
			if c <= p || peak.CompareAndSwap(p, c) {
				break
			}
		}
		started <- struct{}{}
		<-ctx.Done()
		current.Add(-1)
		return nil, ctx.Err()
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	base := runtime.NumGoroutine()
	done := make(chan struct{}, 1)
	go func() {
		ScanHost(ctx, netip.MustParseAddr("192.0.2.10"), Options{Ports: benchPorts(10000, n), ProbeTimeout: time.Second}, NewLimiter(limit), func(model.Port) {})
		done <- struct{}{}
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
		t.Fatalf("goroutine growth %d with %d ports, limit %d", growth, n, limit)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("ScanHost did not return within 2s of cancel")
	}
	waitNoGoroutineLeak(t, base)
	return growth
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

var errSubstitutedDial = errors.New("substituted dial")

func TestClassifyPort(t *testing.T) {
	cases := map[int]string{
		80: "Web", 443: "Web", 8080: "Web", 8443: "Web",
		445: "SMB", 3389: "RDP", 22: "SSH", 21: "FTP",
		515: "Printer", 631: "Printer", 9100: "Printer",
		1: "unknown", 18080: "unknown", 65535: "unknown",
	}
	for port, want := range cases {
		if got := classifyPort(port); got != want {
			t.Errorf("classifyPort(%d) = %q, want %q", port, got, want)
		}
	}
}
