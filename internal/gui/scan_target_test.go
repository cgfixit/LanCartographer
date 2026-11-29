//go:build cgo

package gui

import (
	"context"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/local/lancartographer/internal/model"
	"github.com/local/lancartographer/internal/session"
)

func TestUnsupportedScanTargetPreservesInventory(t *testing.T) {
	u := newTestUI(t)
	h := host("192.168.1.5", model.Port{Number: 3000, State: model.PortOpen})
	u.store.set([]model.Host{h})
	u.refreshTable()
	u.selectedIP = h.IP.String()
	kept := &session.Session{Label: "kept"}
	u.currentSession = kept
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	u.qualityJob = &qualityJob{ctx: ctx, cancel: cancel}

	for _, tc := range []struct {
		target string
		want   string
	}{
		{"::1/128", "only IPv4"},
		{"127.0.0.0/8", "range too large"},
		{"::ffff:10.0.0.0/120", "IPv4-mapped"},
	} {
		t.Run(tc.target, func(t *testing.T) {
			u.subnet.SetText(tc.target)
			u.onScan()
			if u.win.Canvas().Overlays().Top() != nil {
				t.Fatal("confirmation dialog shown for an unsupported target")
			}
			if !strings.Contains(u.statusErr.Text, tc.want) {
				t.Fatalf("status = %q, want %q", u.statusErr.Text, tc.want)
			}
			_, keptHost := u.store.get(h.IP.String())
			if !keptHost || u.scanning || ctx.Err() != nil || u.qualityJob.scanAfter.IsValid() || u.currentSession != kept || u.selectedIP != h.IP.String() || len(u.sorted) != 1 || u.sorted[0].IP != h.IP {
				t.Fatal("unsupported target changed inventory, selection, session, or the running measurement")
			}
		})
	}
}

func TestDeclinedConfirmationPreservesInventory(t *testing.T) {
	u := newTestUI(t)
	h := host("192.168.1.5")
	u.store.set([]model.Host{h})
	u.refreshTable()
	u.selectedIP = h.IP.String()
	kept := &session.Session{Label: "kept"}
	u.currentSession = kept
	// 127.0.0.1/32 is a supported target, so the confirmation dialog is
	// shown. Stop at No: accepting continues into scan.Run, and the Fyne
	// test driver runs engine UI callbacks inline.
	u.subnet.SetText("127.0.0.1/32")
	u.onScan()
	top := u.win.Canvas().Overlays().Top()
	no := buttonNamed(top, "No")
	if no == nil || u.statusErr.Text != "" {
		t.Fatalf("valid loopback target status=%q dialog=%v", u.statusErr.Text, top != nil)
	}
	test.Tap(no)
	_, keptHost := u.store.get(h.IP.String())
	if !keptHost || u.scanning || u.currentSession != kept || u.selectedIP != h.IP.String() || len(u.sorted) != 1 || u.win.Canvas().Overlays().Top() != nil {
		t.Fatal("declining confirmation changed inventory, selection, or session")
	}
}
