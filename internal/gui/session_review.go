//go:build cgo

package gui

import (
	"fmt"
	"net/netip"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"github.com/local/lancartographer/internal/session"
)

var reviewKinds = []session.ChangeKind{
	session.NewAddress, session.MissingAddress, session.MovedAddress,
	session.NowOpen, session.PreviouslyOpen, session.OtherPortState, session.ServiceChange,
	session.CertificateChange, session.DeviceChange,
}

func (v *sessionsView) resetChangeFilter() {
	counts := make(map[session.ChangeKind]int)
	for _, d := range v.comparison.Changes {
		counts[d.Kind]++
	}
	options := []string{fmt.Sprintf("All changes (%d)", len(v.comparison.Changes))}
	v.categories = nil
	var summary []string
	for _, kind := range reviewKinds {
		n := counts[kind]
		if n > 0 {
			v.categories = append(v.categories, kind)
			options = append(options, fmt.Sprintf("%s (%d)", kind, n))
			summary = append(summary, fmt.Sprintf("%s %d", kind, n))
		}
	}
	if len(summary) > 0 {
		v.outcome.SetText(fmt.Sprintf("%d differences  ·  %s", len(v.comparison.Changes), strings.Join(summary, "  ·  ")))
	}
	v.filter.SetOptions(options)
	v.filter.SetSelectedIndex(0)
	if len(summary) == 0 {
		v.filter.Disable()
	} else {
		v.filter.Enable()
	}
}

func (v *sessionsView) filterChanges() {
	category := v.filter.SelectedIndex()
	v.visible = v.visible[:0]
	for i, d := range v.comparison.Changes {
		if category <= 0 || d.Kind == v.categories[category-1] {
			v.visible = append(v.visible, i)
		}
	}
	v.list.Refresh()
	v.list.ScrollToTop()
	v.updateSelectionCount()
}

func (v *sessionsView) updateSelectionCount() {
	hidden := len(v.selected)
	for _, i := range v.visible {
		if v.selected[i] {
			hidden--
		}
	}
	text := fmt.Sprintf("%d selected", len(v.selected))
	if hidden > 0 {
		text += fmt.Sprintf(" (%d hidden)", hidden)
	}
	v.selectionCount.SetText(text)
}

// Inspect the saved observations only. The live table could be from a
// different site, and matching an address alone cannot establish identity.
func (v *sessionsView) showDevice(ip netip.Addr) {
	all := v.comparison.Changes
	var changes []int
	old := ip
	for i, d := range all {
		if d.IP == ip {
			changes = append(changes, i)
			if d.Kind == session.MovedAddress {
				old, _ = netip.ParseAddr(d.Before)
			}
		}
	}
	describe := func(s *session.Session, addr netip.Addr) string {
		for _, h := range s.Hosts {
			if h.IP == addr {
				return fmt.Sprintf("%s  ·  Name %s  ·  Vendor %s", addr, session.Value(h.Name), session.Value(h.Vendor))
			}
		}
		return "Not observed"
	}
	before := widget.NewLabel("Before   " + describe(v.before, old))
	after := widget.NewLabel("After      " + describe(v.after, ip))
	before.Truncation, after.Truncation = fyne.TextTruncateEllipsis, fyne.TextTruncateEllipsis
	list := widget.NewList(func() int { return len(changes) }, func() fyne.CanvasObject {
		label := widget.NewLabel("")
		label.Truncation = fyne.TextTruncateEllipsis
		return label
	}, func(i widget.ListItemID, obj fyne.CanvasObject) {
		d := all[changes[i]]
		obj.(*widget.Label).SetText(fmt.Sprintf("%s: %s → %s", d.Field, session.Value(d.Before), session.Value(d.After)))
	})
	body := container.NewBorder(container.NewVBox(before, after, widget.NewSeparator()), nil, nil, nil, list)
	d := dialog.NewCustom("Device observations · all changes at "+ip.String(), "Close", body, v.win)
	d.Resize(fyne.NewSize(660, 360))
	d.Show()
}
