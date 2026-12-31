//go:build cgo

// Package gui is LanCartographer's Fyne interface: toolbar, live scan
// table, side panel, context menus, favorites, and export. Widget code
// stays thin; every launch or formatting decision lives in actions.go
// as a pure, unit-tested helper.
package gui

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"net/netip"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/local/lancartographer/internal/appdata"
	"github.com/local/lancartographer/internal/authz"
	"github.com/local/lancartographer/internal/discover"
	"github.com/local/lancartographer/internal/export"
	"github.com/local/lancartographer/internal/favorites"
	"github.com/local/lancartographer/internal/model"
	"github.com/local/lancartographer/internal/probe"
	"github.com/local/lancartographer/internal/scan"
	"github.com/local/lancartographer/internal/session"
	"github.com/local/lancartographer/internal/version"
	"github.com/local/lancartographer/internal/winutil"
	"github.com/local/lancartographer/internal/wol"
)

// Version is shown in the About box. It is the shared app version.
const Version = version.Current

// guiDeps binds the outside world so widget code stays decision-free.
type guiDeps struct {
	localSubnets func(includeVirtual bool) ([]netip.Prefix, error)
	isElevated   func() bool
}

// ui carries the window state the toolbar, table, panel, and menus share.
// All fields are touched on the UI thread only; engine goroutines deliver
// updates through fyne.Do.
type ui struct {
	app    fyne.App
	win    fyne.Window
	store  *hostStore
	sorted []model.Host // snapshot behind the table, ordered per sort state

	topBar     *fyne.Container
	subnet     *widget.SelectEntry
	ports      *widget.Entry
	resetPorts *widget.Button
	scanBtn    *widget.Button
	stopBtn    *widget.Button
	themeBtn   *widget.Button
	elevateBtn *widget.Button

	progress *widget.ProgressBar
	split    *container.Split
	table    *widget.Table
	panel    *fyne.Container

	statusBar   *fyne.Container
	statusHosts *widget.Label
	statusPorts *widget.Label
	statusShare *widget.Label
	statusElaps *widget.Label
	statusErr   *widget.Label

	// status-bar rule rectangles, live-recolored by applyTheme
	statusSeparators []*canvas.Rectangle

	// empty-table guidance layer sharing the body stack with the table
	emptyHint  *fyne.Container
	emptyTitle *widget.Label
	emptySub   *widget.Label

	// clickable table header buttons (index-aligned with tableColumns)
	headerBtns []*widget.Button

	// scan state
	scanning       bool
	cancel         context.CancelFunc
	started        time.Time
	tickStop       chan struct{} // closed by finishScan to end the elapsed ticker goroutine
	scanExited     chan struct{} // closed once scan.Run returns, after its name-cache save
	currentSession *session.Session
	scanDone       bool

	qualityView *qualityView
	qualityJob  *qualityJob
	serviceView *serviceView
	connections connectionsUI
	route       routeUI

	// table repaint coalescing: engine events fold into the store per event,
	// but the sort+repaint is throttled so a fast scan costs O(events) store
	// updates, not O(events x n log n) re-sorts. finishScan flushes.
	lastRefresh    time.Time
	throttle       time.Duration
	pendingRefresh bool // a throttled event has not been painted yet
	repaints       int  // test hook: counts full refreshTable invocations

	// table sorting (column index into tableColumns)
	sortCol int
	sortAsc bool

	// last scanned prefix, for the empty-table and scanning hints
	lastPrefix netip.Prefix

	selectedIP string

	settings AppSettings

	deps guiDeps
}

// Run opens the LanCartographer window and blocks until it closes.
func Run() error {
	a := app.NewWithID("com.cgfixit.lancartographer")
	settings := LoadSettings()
	a.Settings().SetTheme(themeFor(settings.Theme))
	w := a.NewWindow("LanCartographer")
	w.Resize(fyne.NewSize(1280, 760))

	u := newUI(a, w, guiDeps{
		localSubnets: discover.LocalSubnets,
		isElevated:   winutil.IsElevated,
	}, settings)
	u.applyTheme(u.settings.Theme)

	u.win.Show()
	u.maybeFirstRun()
	a.Run()
	u.stopScanAndWait(quitScanWait)
	if job := u.qualityJob; job != nil {
		job.cancel()
		<-job.done
	}
	if v := u.serviceView; v != nil && v.job != nil {
		job := v.job
		job.cancel()
		<-job.done
	}
	u.connections.stopAndWait()
	u.route.stopAndWait()
	return nil
}

// newUI builds the full window content without showing it or running the
// event loop, so tests can construct and drive the UI with fyne's test
// harness. Behavior is identical to what Run() used to inline.
func newUI(a fyne.App, w fyne.Window, deps guiDeps, settings AppSettings) *ui {
	u := &ui{
		app:      a,
		win:      w,
		store:    newHostStore(),
		deps:     deps,
		sortCol:  2,
		sortAsc:  true,
		settings: settings,

		throttle: 120 * time.Millisecond,
	}

	u.progress = widget.NewProgressBar()
	u.progress.Hide() // shown only while a scan runs
	u.buildTopBar()
	u.ports = widget.NewEntry()
	u.ports.SetText(probe.DefaultPortsCSV)
	u.ports.SetPlaceHolder("Comma-separated TCP ports, e.g. 3000,5432,8080")
	u.resetPorts = widget.NewButton("Default ports", func() { u.ports.SetText(probe.DefaultPortsCSV) })
	u.buildPanel()
	u.buildTable()
	u.buildStatusBar()
	u.refreshTable()

	u.win.SetContent(container.NewBorder(
		container.NewVBox(u.topBar,
			container.NewBorder(nil, nil, widget.NewLabel("TCP ports"), u.resetPorts, u.ports),
			u.progress),
		u.statusBar, nil, nil,
		u.split))
	u.win.SetMainMenu(u.mainMenu())
	return u
}

// refreshLocalSubnets replaces dropdown suggestions without changing the entered
// target. A failed read leaves no prefix eligible for implicit authorization.
func (u *ui) refreshLocalSubnets() []netip.Prefix {
	prefixes, err := u.deps.localSubnets(false)
	var local []netip.Prefix
	var options []string
	if err == nil {
		for _, prefix := range prefixes {
			p := prefix.Masked()
			local = append(local, p)
			options = append(options, p.String())
		}
	}
	u.subnet.SetOptions(options)
	return local
}

// buildTopBar lays out the editable subnet combo, Scan/Stop, favorites,
// export, theme, and (when unelevated) the elevate button.
func (u *ui) buildTopBar() {
	u.subnet = widget.NewSelectEntry(nil)
	u.subnet.SetPlaceHolder("Subnet, e.g. 10.0.0.0/24")
	if local := u.refreshLocalSubnets(); len(local) > 0 {
		u.subnet.SetText(local[0].String())
	}

	u.scanBtn = widget.NewButtonWithIcon("Scan", theme.MediaPlayIcon(), u.onScan)
	u.scanBtn.Importance = widget.HighImportance
	u.stopBtn = widget.NewButtonWithIcon("Stop", theme.MediaStopIcon(), u.onStop)
	u.stopBtn.Importance = widget.DangerImportance
	u.stopBtn.Disable()

	u.themeBtn = widget.NewButtonWithIcon(themeModeLabel(u.settings.Theme), theme.ColorPaletteIcon(), u.onThemeToggle)

	// Scan controls on the left; tools and output on the right. Favorites
	// live in the File menu, so the toolbar holds only the main workflow.
	items := []fyne.CanvasObject{
		container.NewGridWrap(fyne.NewSize(230, u.subnet.MinSize().Height), u.subnet),
		u.scanBtn,
		u.stopBtn,
		layout.NewSpacer(),
		widget.NewButtonWithIcon("Check Service", theme.SearchIcon(), func() { u.showServiceCheck(nil) }),
		widget.NewButtonWithIcon("Sessions", theme.HistoryIcon(), u.onSessions),
		widget.NewButtonWithIcon("Export", theme.DocumentSaveIcon(), u.onExport),
		u.themeBtn,
	}
	if runtime.GOOS == "windows" && !u.deps.isElevated() {
		u.elevateBtn = widget.NewButtonWithIcon("Elevate", theme.LoginIcon(), u.onElevate)
		items = append(items, u.elevateBtn)
	}
	u.topBar = container.NewHBox(items...)
}

// statusReminder is the short standing authorization reminder shown in the
// status bar; the full authz.Notice stays in first-run, About, and the scan
// confirmation dialog.
const statusReminder = "Scan only networks you own or have authorization to inventory."

// buildStatusBar creates the bottom strip: counts and the scan state
// ("Ready", "Scanning · 3s", a duration, or "Stopped · 2s") separated by
// thin rules on the left, and the standing authorization reminder on the
// right.
func (u *ui) buildStatusBar() {
	u.statusHosts = widget.NewLabel(plural(0, "host"))
	u.statusPorts = widget.NewLabel(plural(0, "open port"))
	u.statusShare = widget.NewLabel(plural(0, "share"))
	u.statusElaps = widget.NewLabel("Ready")
	u.statusErr = widget.NewLabel("")
	reminder := widget.NewLabel(statusReminder)
	reminder.Importance = widget.WarningImportance
	reminder.Alignment = fyne.TextAlignTrailing
	// Measure the natural size BEFORE enabling truncation: an
	// ellipsis-truncated label reports a collapsed MinSize, which is what
	// shrunk the Border right slot to "…" at every window width. The
	// GridWrap pins the full-sentence width as the minimum; on very narrow
	// windows the label still ellipsizes within it.
	// A little slack keeps the sentence whole after a runtime theme switch,
	// whose text metrics can differ by a few pixels from the startup theme.
	reminderMin := reminder.MinSize().AddWidthHeight(12, 0)
	reminder.Truncation = fyne.TextTruncateEllipsis
	u.statusSeparators = nil
	counters := container.NewHBox(
		u.statusHosts, u.thinSeparator(), u.statusPorts, u.thinSeparator(),
		u.statusShare, u.thinSeparator(), u.statusElaps, u.thinSeparator(),
		u.statusErr)
	u.statusBar = container.NewBorder(nil, nil, counters,
		container.NewGridWrap(reminderMin, reminder))
}

// statusSeparators tracks the live status-bar rule rectangles so applyTheme
// can re-resolve their fill: canvas colors are captured at build time, so a
// theme toggle would otherwise leave the 1px rules in the old theme's color.
// It is per-ui state (not package state) so repeated window builds in one
// process, including tests, do not accumulate stale rectangles.

// thinSeparator returns a 1px-wide vertical rule for the status bar; a
// widget.Separator in an HBox lays out horizontally, which reads wrong.
func (u *ui) thinSeparator() fyne.CanvasObject {
	rule := canvas.NewRectangle(theme.Color(theme.ColorNameSeparator))
	u.statusSeparators = append(u.statusSeparators, rule)
	return container.NewGridWrap(fyne.NewSize(1, 16), rule)
}

// refreshStatus recomputes the status-bar counts from the store.
func (u *ui) refreshStatus() {
	hosts, openPorts, shares := u.store.counts()
	u.statusHosts.SetText(plural(hosts, "host"))
	u.statusPorts.SetText(plural(openPorts, "open port"))
	u.statusShare.SetText(plural(shares, "share"))
}

// refreshTable copies the store into table order and repaints.
func (u *ui) refreshTable() {
	u.sorted = u.store.copyHosts()
	sortHosts(u.sorted, u.sortCol, u.sortAsc)
	u.table.Refresh()
	u.refreshStatus()
	u.updateEmptyHint()
	u.refreshConnectionInventory()
	u.lastRefresh = time.Now()
	u.pendingRefresh = false
	u.repaints++
}

// maybeRefreshTable updates only the empty-state hint inside the throttle
// window and marks the table as pending. flushPendingRefresh, the next
// event, or finishScan renders the inventory.
func (u *ui) maybeRefreshTable() {
	if u.throttle > 0 && time.Since(u.lastRefresh) < u.throttle {
		u.pendingRefresh = true
		u.updateEmptyHint()
		return
	}
	u.refreshTable()
}

// flushPendingRefresh paints a throttled update once its window has passed.
// Progress events and the elapsed ticker call it, so the last host found
// before a long run of unanswered addresses still appears during the scan.
func (u *ui) flushPendingRefresh() {
	if u.pendingRefresh {
		u.maybeRefreshTable()
	}
}

// quitScanWait bounds how long quitting waits for a cancelled scan to
// unwind. The engine normally returns well under a second.
const quitScanWait = 5 * time.Second

// stopScanAndWait cancels a running scan and waits up to limit for scan.Run
// to return, so its deferred hostname-cache save completes before the
// process exits. It reports whether the engine returned in time.
func (u *ui) stopScanAndWait(limit time.Duration) bool {
	cancel, exited := u.cancel, u.scanExited
	if cancel == nil || exited == nil {
		return true
	}
	cancel()
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-exited:
		return true
	case <-timer.C:
		return false
	}
}

// mainMenu builds File, Tools and Help. Internet Quality is macOS-only.
func (u *ui) mainMenu() *fyne.MainMenu {
	file := fyne.NewMenu("File",
		fyne.NewMenuItem("Sessions…", u.onSessions),
		fyne.NewMenuItem("Export…", u.onExport),
		fyne.NewMenuItem("Save Favorites", u.onSaveFavorites),
		fyne.NewMenuItem("Load Favorites", u.onLoadFavorites),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Quit", func() { u.app.Quit() }),
	)
	help := fyne.NewMenu("Help",
		fyne.NewMenuItem("About LanCartographer", func() {
			dialog.ShowInformation("About LanCartographer", aboutText(), u.win)
		}),
	)
	tools := fyne.NewMenu("Tools", fyne.NewMenuItem("Check Service…", func() { u.showServiceCheck(nil) }))
	if runtime.GOOS == "darwin" {
		tools.Items = append(tools.Items, fyne.NewMenuItem("Internet Quality…", u.showInternetQuality))
	}
	tools.Items = append(tools.Items, u.connectionsMenu()...)
	tools.Items = append(tools.Items, u.routeMenu()...)
	return fyne.NewMainMenu(file, tools, help)
}

// aboutText is the About box body: version, license, authorization notice,
// and build target.
func aboutText() string {
	return fmt.Sprintf("LanCartographer %s — LAN inventory.\n\n"+
		"MIT License.\n\n%s\n\nBuilt for %s/%s.", Version, authz.Notice, runtime.GOOS, runtime.GOARCH)
}

// firstRunPath is the per-user marker recording that the operator has seen
// the authorization notice.
func firstRunPath() (string, error) {
	return appdata.Path("firstrun_seen")
}

// maybeFirstRun shows the authorization dialog on first launch; the "I
// understand" button persists the marker so it never appears again.
func (u *ui) maybeFirstRun() {
	p, pathErr := firstRunPath()
	if pathErr == nil {
		if _, err := os.Stat(p); err == nil {
			return
		}
	}
	label := widget.NewLabel(authz.Notice)
	label.Wrapping = fyne.TextWrapWord
	how := widget.NewLabel("You choose every range before it is scanned, and anything outside your local subnets asks for confirmation first.")
	how.Wrapping = fyne.TextWrapWord
	how.TextStyle = fyne.TextStyle{Italic: true}
	var d dialog.Dialog
	understand := widget.NewButton("I understand", func() {
		d.Hide()
		err := pathErr
		if err == nil {
			err = appdata.WriteFile(p, []byte(time.Now().Format(time.RFC3339)))
		}
		if err != nil {
			dialog.ShowError(fmt.Errorf("could not record that you saw this notice, so it will show again next launch: %w", err), u.win)
		}
	})
	understand.Importance = widget.HighImportance
	// Only the button records the marker; dismissing any other way shows
	// the notice again on the next launch, as before.
	d = dialog.NewCustomWithoutButtons("Before you scan",
		container.NewVBox(label, how, container.NewCenter(understand)), u.win)
	d.Resize(fyne.NewSize(560, 0))
	d.Show()
}

// fixedVariant is Fyne's default theme pinned to one variant, which is what
// the deprecated theme.DarkTheme/LightTheme returned.
type fixedVariant struct {
	fyne.Theme
	variant fyne.ThemeVariant
}

func (t fixedVariant) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(n, t.variant)
}

// themeFor returns the app theme for a saved mode; anything but "dark" is light.
func themeFor(mode string) fyne.Theme {
	if mode == "dark" {
		return fixedVariant{theme.DefaultTheme(), theme.VariantDark}
	}
	return fixedVariant{theme.DefaultTheme(), theme.VariantLight}
}

// applyTheme switches the app-wide theme; anything but "dark" means light.
// Status-bar separators captured their color at build time, so re-resolve
// them here after the switch.
func (u *ui) applyTheme(mode string) {
	fyne.CurrentApp().Settings().SetTheme(themeFor(mode))
	for _, rule := range u.statusSeparators {
		rule.FillColor = theme.Color(theme.ColorNameSeparator)
		rule.Refresh()
	}
	if u.table != nil {
		u.table.Refresh() // re-tint the selected row for the new theme
	}
}

// onThemeToggle flips between the light and dark themes and persists the
// choice; a save failure is reported in the status bar, never fatal.
func (u *ui) onThemeToggle() {
	if u.settings.Theme == "dark" {
		u.settings.Theme = "light"
	} else {
		u.settings.Theme = "dark"
	}
	u.applyTheme(u.settings.Theme)
	u.themeBtn.SetText(themeModeLabel(u.settings.Theme))
	if err := SaveSettings(u.settings); err != nil {
		u.statusErr.SetText("settings: " + err.Error())
	}
}

func scanOptions(ports []int) probe.Options {
	return probe.Options{
		Ports:        ports,
		DialTimeout:  400 * time.Millisecond,
		ProbeTimeout: 800 * time.Millisecond,
		Concurrency:  128,
	}
}

// onScan parses the subnet field. startScan rejects an unsupported target
// before the confirmation gate or any inventory replacement.
func (u *ui) onScan() {
	u.statusErr.SetText("")
	p, err := netip.ParsePrefix(strings.TrimSpace(u.subnet.Text))
	if err != nil {
		u.statusErr.SetText("invalid subnet: " + err.Error())
		return
	}
	ports, err := probe.ParsePorts(u.ports.Text)
	if err != nil {
		u.statusErr.SetText("TCP ports: " + err.Error())
		return
	}
	u.startScan(p.Masked(), ports, false)
}

// confirmed records an explicit Yes for this exact target. A queued scan
// without that approval must check the current interfaces again at dispatch.
func (u *ui) startScan(target netip.Prefix, ports []int, confirmed bool) {
	if u.scanning {
		return
	}
	// Refuse before confirmation, Internet Quality queueing, or inventory
	// replacement. A queued scan still rechecks authorization below, and
	// Run repeats this check.
	if err := scan.ValidateTarget(target); err != nil {
		u.statusErr.SetText(err.Error())
		return
	}
	if !confirmed && authz.NeedsConfirmation(target, u.refreshLocalSubnets()) {
		dialog.ShowConfirm("Confirm scan target",
			authz.Notice+"\n\nYou asked to scan "+target.String()+", which is outside your local subnets, not private space, or broader than a /22.\n\nScan anyway?",
			func(ok bool) {
				if ok {
					u.startScan(target, ports, true)
				}
			}, u.win)
		return
	}
	if job := u.qualityJob; job != nil {
		if !job.scanAfter.IsValid() {
			job.scanAfter = target
			job.portsAfter = ports
			job.scanConfirmed = confirmed
			u.scanBtn.Disable()
			u.ports.Disable()
			u.resetPorts.Disable()
			u.cancelInternetQuality()
		}
		return
	}
	u.store = newHostStore()
	u.selectedIP = ""
	u.lastPrefix = target
	u.scanning = true
	u.refreshQualityControls()
	u.started = time.Now()
	u.scanBtn.Disable()
	u.ports.Disable()
	u.resetPorts.Disable()
	u.stopBtn.Enable()
	u.progress.SetValue(0)
	u.progress.Show()
	u.statusElaps.SetText("Scanning · 0s")
	u.showPanelPlaceholder()
	u.refreshTable()

	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	u.tickStop = make(chan struct{})
	stop := u.tickStop
	started := u.started
	ticker := time.NewTicker(500 * time.Millisecond)
	go func() {
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				elapsed := time.Since(started).Round(time.Second)
				fyne.Do(func() { u.onScanTick(stop, elapsed) })
			case <-stop:
				return
			}
		}
	}()

	opts := scanOptions(ports)
	snapshot := session.New(target, opts, Version)
	snapshot.StartedAt = u.started.UTC()
	u.currentSession = &snapshot
	u.scanDone = false
	out := make(chan scan.Event, 64)
	result := make(chan error, 1)
	exited := make(chan struct{})
	u.scanExited = exited
	go func() {
		err := scan.Run(ctx, target, opts, out)
		close(exited)
		result <- err
		close(out)
	}()
	go func() {
		for ev := range out {
			ev := ev
			fyne.Do(func() { u.applyEvent(ev) })
		}
		err := <-result
		fyne.Do(func() {
			u.endSession(err)
			u.finishScan()
		})
	}()
}

// onScanTick runs on the UI thread for each elapsed-time tick. stop names
// the scan that queued the tick: one queued just before finishScan, or by an
// earlier scan, must not overwrite the final time, "Stopped", or a newer
// scan's status.
func (u *ui) onScanTick(stop chan struct{}, elapsed time.Duration) {
	if stop == nil || u.tickStop != stop {
		return
	}
	u.statusElaps.SetText("Scanning · " + elapsed.String())
	u.flushPendingRefresh()
}

// applyEvent folds one engine event into the UI state. Store updates apply
// per event (correctness-critical); repaints are throttled except for the
// terminal events, which always flush so the settled state is exact.
func (u *ui) applyEvent(ev scan.Event) {
	switch ev.Kind {
	case scan.EventHostFound, scan.EventPortFound, scan.EventShareFound:
		u.store.apply(ev)
		u.maybeRefreshTable()
		if u.selectedIP == ev.Host.IP.String() {
			u.showSelectedHost()
		}
	case scan.EventProgress:
		u.progress.SetValue(ev.Progress)
		u.flushPendingRefresh()
		if u.currentSession != nil {
			u.currentSession.Progress = ev.Progress
		}
	case scan.EventDone:
		u.scanDone = true
		if u.currentSession != nil {
			u.currentSession.Progress = 1
		}
		u.progress.SetValue(1)
		u.refreshTable()
	}
}

// finishScan runs on the UI thread once the engine's channel has closed.
func (u *ui) finishScan() {
	if u.tickStop != nil {
		close(u.tickStop) // ends the elapsed-ticker goroutine
		u.tickStop = nil
	}
	u.scanning = false
	u.refreshQualityControls()
	u.cancel = nil
	u.scanBtn.Enable()
	u.ports.Enable()
	u.resetPorts.Enable()
	u.stopBtn.Disable()
	u.progress.Hide()
	took := time.Since(u.started).Round(time.Millisecond).String()
	if u.scanDone {
		u.statusElaps.SetText(took)
	} else {
		u.statusElaps.SetText("Stopped · " + took)
	}
	u.refreshTable() // final flush: settled state is exact even if throttled
}

// onStop cancels the scan context; the engine unwinds in under a second.
func (u *ui) onStop() {
	if u.cancel != nil {
		u.cancel()
	}
}

// onSaveFavorites persists the current inventory as favorites.
func (u *ui) onSaveFavorites() {
	if u.scanning {
		dialog.ShowInformation("Scan in progress", "Stop the scan before saving favorites.", u.win)
		return
	}
	hosts := u.store.snapshot()
	saved := func() { u.statusErr.SetText("Saved " + plural(len(hosts), "favorite")) }
	err := favorites.Save(hosts, false)
	switch {
	case err == nil:
		saved()
	case errors.Is(err, favorites.ErrEmpty):
		u.statusErr.SetText("Nothing to save: the inventory is empty")
	case errors.Is(err, favorites.ErrExists):
		old, skipped, readErr := favorites.Load()
		message := "Replace saved favorites with " + plural(len(hosts), "host") + "?"
		if readErr == nil {
			message = "Replace " + plural(len(old)+skipped, "saved favorite") + " with " + plural(len(hosts), "host") + "?"
		}
		dialog.ShowConfirm("Replace saved favorites?", message, func(yes bool) {
			if !yes {
				return
			}
			if u.scanning {
				dialog.ShowInformation("Scan in progress", "Stop the scan before saving favorites.", u.win)
				return
			}
			if err := favorites.Save(hosts, true); err != nil {
				dialog.ShowError(err, u.win)
				return
			}
			saved()
		}, u.win)
	default:
		dialog.ShowError(err, u.win)
	}
}

// onLoadFavorites loads saved favorites into the table WITHOUT scanning.
func (u *ui) onLoadFavorites() {
	if u.scanning {
		dialog.ShowInformation("Scan in progress", "Stop the scan before replacing the inventory.", u.win)
		return
	}
	hosts, skipped, err := favorites.Load()
	if err != nil {
		dialog.ShowError(err, u.win)
		return
	}
	message := ""
	if skipped > 0 {
		message = "Skipped " + plural(skipped, "non-IPv4 favorite")
	} else if len(hosts) == 0 {
		message = "No saved favorites"
	}
	u.statusErr.SetText(message)
	if len(hosts) == 0 {
		return
	}
	u.store.set(hosts)
	u.currentSession = nil // favorites carry no scan coverage or completion metadata
	u.selectedIP = ""
	u.showPanelPlaceholder()
	u.refreshTable()
}

// onExport collects the destination without opening it before replacement.
func (u *ui) onExport() {
	if u.scanning {
		dialog.ShowInformation("Scan in progress", "Stop the scan before exporting the inventory.", u.win)
		return
	}
	if u.store.len() == 0 {
		u.statusErr.SetText("Nothing to export: the inventory is empty")
		return
	}
	path, err := appdata.Path("inventory.csv")
	if err != nil {
		dialog.ShowError(err, u.win)
		return
	}
	showSavePath(u.win, "Export inventory", path, func(path string) error {
		if u.scanning {
			return fmt.Errorf("export: stop the scan before exporting the inventory")
		}
		hosts := u.store.snapshot()
		if len(hosts) == 0 {
			return fmt.Errorf("export: nothing to export: the inventory is empty")
		}
		format := "csv"
		switch strings.ToLower(filepath.Ext(path)) {
		case ".csv":
		case ".json":
			format = "json"
		default:
			return fmt.Errorf("export: enter a .csv or .json file path")
		}
		return export.ToFile(path, hosts, format)
	})
}

// onElevate relaunches the same executable elevated and exits this
// instance so only one window remains.
func (u *ui) onElevate() {
	if err := winutil.RelaunchElevated(); err != nil {
		dialog.ShowError(err, u.win)
		return
	}
	u.app.Quit()
}

// showSelectedHost repaints the side panel for the current selection.
func (u *ui) showSelectedHost() {
	h, ok := u.store.get(u.selectedIP)
	if !ok {
		u.showPanelPlaceholder()
		return
	}
	u.showHost(h)
}

// sendWOL fires one magic packet for the host at broadcast on a goroutine,
// bounded by a 3s context; errors land in the status bar.
func (u *ui) sendWOL(h model.Host, broadcast string) {
	mac, err := parseMAC(h.MAC)
	if err != nil {
		return
	}
	pkt, err := wol.MagicPacket(mac)
	if err != nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := wol.Send(ctx, pkt, broadcast); err != nil {
			fyne.Do(func() { u.statusErr.SetText("Wake-on-LAN: " + err.Error()) })
		}
	}()
}
