//go:build cgo

package gui

import (
	"context"
	"net/netip"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/local/lancartographer/internal/appdata"
	"github.com/local/lancartographer/internal/favorites"
	"github.com/local/lancartographer/internal/model"
	"github.com/local/lancartographer/internal/probe"
	"github.com/local/lancartographer/internal/scan"
	"github.com/local/lancartographer/internal/session"
)

func TestSessionCaptureCompletionCancellationAndFavorites(t *testing.T) {
	u := newTestUI(t)
	start := func() {
		s := session.New(netip.MustParsePrefix("192.0.2.0/24"), probe.Options{Ports: []int{80}, DialTimeout: 400 * time.Millisecond, ProbeTimeout: 800 * time.Millisecond, Concurrency: 128}, Version)
		u.currentSession = &s
		u.scanDone = false
		u.store = newHostStore()
	}
	start()
	u.applyEvent(portEvent("192.0.2.10", 80))
	u.applyEvent(scan.Event{Kind: scan.EventProgress, Progress: .5})
	u.endSession(context.Canceled)
	if u.currentSession.State != session.Cancelled || u.currentSession.Progress != .5 || len(u.currentSession.Hosts) != 1 {
		t.Fatal("cancelled snapshot lost partial evidence")
	}
	start()
	u.applyEvent(scan.Event{Kind: scan.EventHostFound, Host: model.Host{IP: netip.MustParseAddr("192.0.2.10"), Name: "baseline", Ports: []model.Port{{Number: 80, State: model.PortOpen}}}})
	u.applyEvent(scan.Event{Kind: scan.EventDone, Progress: 1})
	u.endSession(nil)
	if u.currentSession.State != session.Complete || u.currentSession.FinishedAt.IsZero() {
		t.Fatal("completed snapshot missing terminal metadata")
	}
	u.store.hosts["192.0.2.10"].Ports[0].State = model.PortClosed
	if u.currentSession.Hosts[0].Ports[0].State != model.PortOpen {
		t.Fatal("snapshot changed with live inventory")
	}
	u.onSaveFavorites()
	u.onLoadFavorites()
	if u.currentSession != nil {
		t.Fatal("favorites retained scan coverage")
	}
}

func TestLoadFavoritesPreservesStateWithoutIPv4Rows(t *testing.T) {
	u := newTestUI(t)
	h := host("127.0.0.1")
	u.store.set([]model.Host{h})
	u.selectedIP = h.IP.String()
	s := &session.Session{}
	u.currentSession = s
	check := func(message string) {
		t.Helper()
		u.onLoadFavorites()
		if _, ok := u.store.get(h.IP.String()); !ok || u.currentSession != s || u.selectedIP != h.IP.String() || u.statusErr.Text != message {
			t.Fatalf("load changed inventory, selection or session, or reported %q instead of %q", u.statusErr.Text, message)
		}
	}
	check("No saved favorites")
	path, err := appdata.Path("favorites.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := appdata.WriteFile(path, []byte("[]\n")); err != nil {
		t.Fatal(err)
	}
	check("No saved favorites")
	if err := favorites.Save([]model.Host{host("::1")}, true); err != nil {
		t.Fatal(err)
	}
	check("Skipped 1 non-IPv4 favorite")
	if err := favorites.Save([]model.Host{h, host("::1")}, true); err != nil {
		t.Fatal(err)
	}
	u.onLoadFavorites()
	if u.currentSession != nil || len(u.sorted) != 1 || u.sorted[0].IP != h.IP || u.statusErr.Text != "Skipped 1 non-IPv4 favorite" {
		t.Fatal("mixed favorites did not replace inventory with IPv4 rows and report the skip")
	}
	if err := favorites.Save([]model.Host{h}, true); err != nil {
		t.Fatal(err)
	}
	u.onLoadFavorites()
	if u.statusErr.Text != "" {
		t.Fatal("valid favorites retained a stale skip count")
	}
}

func TestSessionsSelectionPreviewAndSnapshotOwnership(t *testing.T) {
	u := newTestUI(t)
	s := session.New(netip.MustParsePrefix("192.0.2.0/24"), probe.Options{Ports: []int{80}, DialTimeout: 400 * time.Millisecond, ProbeTimeout: 800 * time.Millisecond, Concurrency: 128}, Version)
	s.Context, s.Label, s.State, s.Progress = "private-site", "After", session.Complete, 1
	s.FinishedAt = s.StartedAt.Add(time.Second)
	s.Source = session.Source{OS: "darwin", Arch: "arm64", Interfaces: []string{"fixture 192.0.2.1/24"}}
	s.Hosts = []model.Host{{IP: netip.MustParseAddr("192.0.2.10"), Name: "private-after", Ports: []model.Port{{Number: 80, State: model.PortOpen}}}}
	u.currentSession = &s
	v := u.newSessionsView()
	defer v.win.Close()
	before := s.Clone()
	before.Hosts[0].Name = "private-before"
	v.before = &before
	v.recompare()
	if len(v.comparison.Changes) != 1 || !v.exportBtn.Disabled() {
		t.Fatal("unexpected initial comparison/selection")
	}
	row := v.list.CreateItem().(*fyne.Container)
	v.list.UpdateItem(0, row)
	test.Tap(row.Objects[1].(*widget.Check))
	if v.exportBtn.Disabled() || !strings.Contains(v.preview.Text, "Selected differences: 1 of 1") || strings.Contains(v.preview.Text, "private") {
		t.Fatal("selection did not produce a redacted preview")
	}
	test.Tap(v.redact)
	if !strings.Contains(v.preview.Text, "private-after") {
		t.Fatal("explicit identifier opt-in did not update preview")
	}
	v.previewScroll.Offset.Y = 200
	v.context.SetText("different-site")
	if v.previewScroll.Offset.Y != 0 || u.currentSession.Context != "private-site" || !v.exportBtn.Disabled() || !strings.Contains(v.outcome.Text, "Not comparable") {
		t.Fatal("editing context changed live state or retained stale evidence")
	}
	v.setAfter(s.Clone())
	v.after.State = session.Cancelled
	v.recompare()
	if len(v.comparison.Changes) != 0 || !strings.Contains(v.outcome.Text, "incomplete") {
		t.Fatal("partial scan compared as completed")
	}
}

func TestSessionsOpenFileDialog(t *testing.T) {
	u := newTestUI(t)
	v := u.newSessionsView()
	defer v.win.Close()
	v.win.Show()
	v.open(true)
	if len(v.win.Canvas().Overlays().List()) == 0 {
		t.Fatal("opening a session did not show a file dialog")
	}
}

func TestPrepareRescanOnlyFillsInputs(t *testing.T) {
	u := newTestUI(t)
	u.subnet.SetText("127.0.0.1/32")
	u.ports.SetText("80")
	old := &session.Session{}
	u.currentSession = old
	u.store.set([]model.Host{host("127.0.0.1")})
	v := u.newSessionsView()
	defer v.win.Close()
	v.win.Show()
	if !v.prepareBtn.Disabled() {
		t.Fatal("prepare enabled without Before")
	}
	b := session.New(netip.MustParsePrefix("192.0.2.0/24"), scanOptions([]int{443, 80}), Version)
	b.State = session.Complete
	v.before = &b
	v.recompare()
	for _, action := range []string{"Cancel", "busy", "Fill fields"} {
		test.Tap(v.prepareBtn)
		if action == "busy" {
			u.scanBtn.Disable()
			test.Tap(buttonNamed(v.win.Canvas().Overlays().Top(), "Fill fields"))
			test.Tap(buttonNamed(v.win.Canvas().Overlays().Top(), "OK"))
			u.scanBtn.Enable()
		} else {
			test.Tap(buttonNamed(v.win.Canvas().Overlays().Top(), action))
		}
		wantTarget, wantPorts := "127.0.0.1/32", "80"
		if action == "Fill fields" {
			wantTarget, wantPorts = "192.0.2.0/24", "80,443"
		}
		if u.subnet.Text != wantTarget || u.ports.Text != wantPorts || u.scanning || u.currentSession != old || u.store.len() != 1 {
			t.Fatalf("%s changed live state or filled incorrect inputs", action)
		}
	}
}

func TestSessionFilteredEvidence(t *testing.T) {
	u := newTestUI(t)
	v := u.newSessionsView()
	defer v.win.Close()
	v.win.Show()
	b := session.New(netip.MustParsePrefix("192.0.2.0/24"), scanOptions([]int{80}), Version)
	b.Source = session.Source{OS: "darwin", Arch: "arm64", Interfaces: []string{"fixture"}}
	b.Context, b.State, b.Progress, b.FinishedAt = "lab", session.Complete, 1, b.StartedAt
	b.Hosts = []model.Host{{IP: netip.MustParseAddr("192.0.2.10"), Name: "original", Ports: []model.Port{{Number: 80, State: model.PortClosed}}}}
	a := b.Clone()
	a.Hosts[0].Name = "renamed"
	a.Hosts[0].Ports[0].State = model.PortOpen
	v.before = &b
	v.setAfter(a)
	if strings.Contains(v.outcome.Text, "app versions") {
		t.Fatal("matching app versions produced a note")
	}
	v.after.AppVersion = "0.2.0"
	v.recompare()
	if len(v.comparison.Changes) != 2 || !strings.Contains(v.outcome.Text, "Device details 1") || !strings.Contains(v.outcome.Text, "0.2.0") {
		t.Fatalf("app version difference blocked or was not noted: %s", v.outcome.Text)
	}
	v.after.AppVersion = Version
	v.recompare()
	v.filter.SetSelected("Now open (1)")
	if v.list.Length() != 1 || !strings.Contains(v.outcome.Text, "Device details 1") {
		t.Fatal("missing category counts or incorrect filtered length")
	}
	row := v.list.CreateItem().(*fyne.Container)
	v.list.UpdateItem(0, row)
	test.Tap(row.Objects[1].(*widget.Check))
	if !strings.Contains(v.preview.Text, "TCP 80 state") || strings.Contains(v.preview.Text, " | Name") {
		t.Fatal("filtered index selected a different change")
	}
	v.filter.SetSelected("Device details (1)")
	v.list.UpdateItem(0, row)
	if row.Objects[1].(*widget.Check).Checked || !strings.Contains(v.selectionCount.Text, "1 hidden") {
		t.Fatal("filtered row reused the previous selection")
	}
	test.Tap(buttonNamed(v.win.Content(), "Select visible"))
	if !strings.Contains(v.preview.Text, "Selected differences: 2 of 2") || strings.Contains(v.preview.Text, "renamed") || strings.Contains(v.preview.Text, "192.0.2.") {
		t.Fatal("filtered bulk selection lost evidence or leaked identifiers")
	}
	test.Tap(buttonNamed(v.win.Content(), "Clear selection"))
	if !v.exportBtn.Disabled() || len(v.selected) != 0 {
		t.Fatal("hidden selection survived clear")
	}
	test.Tap(buttonNamed(v.win.Content(), "Select visible"))
	v.context.SetText("other")
	if !v.exportBtn.Disabled() || v.list.Length() != 0 || !v.filter.Disabled() || len(v.selected) != 0 {
		t.Fatal("incompatible pair retained a filter or stale evidence")
	}
}
