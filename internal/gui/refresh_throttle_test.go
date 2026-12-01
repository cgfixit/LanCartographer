//go:build cgo

package gui

import (
	"net/netip"
	"testing"
	"time"

	"github.com/local/lancartographer/internal/model"
	"github.com/local/lancartographer/internal/scan"
)

func portEvent(ip string, port int) scan.Event {
	return scan.Event{
		Kind: scan.EventPortFound,
		Host: model.Host{
			IP:    netip.MustParseAddr(ip),
			Ports: []model.Port{{Number: port, State: model.PortOpen}},
		},
	}
}

// TestApplyEventCoalescesRapidRepaints proves the scan hot path applies
// every event to the store but does not pay a full sort+repaint per event:
// two rapid PortFound events inside the throttle window must coalesce into
// zero repaints, and finishScan must flush the exact settled state. The
// throttle is widened to a minute so the test never depends on wall time.
func TestApplyEventCoalescesRapidRepaints(t *testing.T) {
	u := newTestUI(t)
	u.throttle = time.Minute
	base := u.repaints

	u.applyEvent(portEvent("192.168.1.10", 445))
	u.applyEvent(portEvent("192.168.1.11", 22))

	if got := u.repaints - base; got != 0 {
		t.Fatalf("two rapid events caused %d full refreshes, want 0 (throttled)", got)
	}
	if got := u.store.len(); got != 2 {
		t.Fatalf("store.len() = %d, want 2: store updates must apply per event", got)
	}

	u.finishScan()

	if got := u.repaints - base; got != 1 {
		t.Fatalf("finishScan triggered %d flushes, want 1", got)
	}
	if got := len(u.sorted); got != 2 {
		t.Fatalf("len(sorted) = %d after flush, want 2", got)
	}
}

// TestApplyEventDoneAlwaysFlushes proves the terminal event bypasses the
// throttle even when the previous event just repainted.
func TestApplyEventDoneAlwaysFlushes(t *testing.T) {
	u := newTestUI(t)
	u.throttle = time.Minute
	u.refreshTable() // fresh lastRefresh inside the throttle window
	base := u.repaints

	u.applyEvent(scan.Event{Kind: scan.EventDone, Progress: 1})

	if got := u.repaints - base; got != 1 {
		t.Fatalf("EventDone caused %d full refreshes, want 1 (never throttled)", got)
	}
}

// TestThrottledEventPaintsOnLaterProgress covers a host found inside the
// throttle window followed only by progress events, as in a dead-host tail.
// The host must be painted once the window passes, not only at finishScan.
func TestThrottledEventPaintsOnLaterProgress(t *testing.T) {
	u := newTestUI(t)
	u.throttle = 20 * time.Millisecond
	u.refreshTable()
	base := u.repaints

	u.applyEvent(portEvent("192.168.1.10", 445))
	if got := u.repaints - base; got != 0 {
		t.Fatalf("event inside the window caused %d refreshes, want 0", got)
	}
	u.applyEvent(scan.Event{Kind: scan.EventProgress, Progress: 0.5})
	if got := u.repaints - base; got != 0 {
		t.Fatalf("progress inside the window caused %d refreshes, want 0", got)
	}

	time.Sleep(2 * u.throttle)
	u.applyEvent(scan.Event{Kind: scan.EventProgress, Progress: 0.6})
	if got := u.repaints - base; got != 1 {
		t.Fatalf("progress after the window caused %d refreshes, want 1", got)
	}
	if got := len(u.sorted); got != 1 {
		t.Fatalf("len(sorted) = %d after catch-up, want 1", got)
	}

	u.applyEvent(scan.Event{Kind: scan.EventProgress, Progress: 0.7})
	if got := u.repaints - base; got != 1 {
		t.Fatalf("progress with nothing pending caused %d refreshes, want 1", got)
	}
}

// TestScanTickIgnoredAfterFinish covers a tick queued just before
// finishScan: it must not replace the final status with "Scanning".
func TestScanTickIgnoredAfterFinish(t *testing.T) {
	u := newTestUI(t)
	stop := make(chan struct{})
	u.tickStop = stop
	u.started = time.Now()
	u.scanDone = false

	u.onScanTick(stop, 2*time.Second)
	if got := u.statusElaps.Text; got != "Scanning · 2s" {
		t.Fatalf("live tick status = %q, want Scanning · 2s", got)
	}

	u.finishScan()
	final := u.statusElaps.Text
	u.onScanTick(stop, 3*time.Second)
	if got := u.statusElaps.Text; got != final {
		t.Fatalf("stale tick changed status from %q to %q", final, got)
	}

	u.tickStop = make(chan struct{}) // a newer scan
	u.onScanTick(stop, 4*time.Second)
	if got := u.statusElaps.Text; got != final {
		t.Fatalf("earlier scan's tick changed status to %q", got)
	}
}

// TestStopScanAndWait covers quitting during a scan: the scan is cancelled
// and quitting waits for the engine, but never longer than the limit.
func TestStopScanAndWait(t *testing.T) {
	u := newTestUI(t)
	if !u.stopScanAndWait(time.Millisecond) {
		t.Fatal("no scan: stopScanAndWait = false, want true")
	}

	exited := make(chan struct{})
	cancelled := false
	u.cancel = func() {
		if !cancelled {
			cancelled = true
			close(exited)
		}
	}
	u.scanExited = exited
	if !u.stopScanAndWait(time.Second) {
		t.Fatal("engine returned after cancel: stopScanAndWait = false, want true")
	}
	if !cancelled {
		t.Fatal("stopScanAndWait did not cancel the scan")
	}

	u.cancel = func() {}
	u.scanExited = make(chan struct{})
	start := time.Now()
	if u.stopScanAndWait(20 * time.Millisecond) {
		t.Fatal("engine never returned: stopScanAndWait = true, want false")
	}
	if waited := time.Since(start); waited > time.Second {
		t.Fatalf("stopScanAndWait waited %v, want about the 20ms limit", waited)
	}
}
