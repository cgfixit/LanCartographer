//go:build cgo

package gui

import (
	"testing"

	"github.com/local/lancartographer/internal/probe"
)

func TestCopyItemLeavesClipboardWhenValueUnusable(t *testing.T) {
	u := newTestUI(t)
	const prior = "previous-host"
	cases := []struct {
		label    string
		text     string
		disabled bool
	}{
		{"Copy IP", "127.0.0.1", false},
		{"Copy MAC", "aa:bb:cc:dd:ee:ff", false},
		{"Copy name", "Team Files", false},
		{"Copy MAC", "", true},
		{"Copy name", "", true},
		{"Copy UNC", "", true},
		{"Copy MAC", probe.MacNeedsElevation, true},
	}
	for _, tc := range cases {
		t.Run(tc.label+"/"+tc.text, func(t *testing.T) {
			u.app.Clipboard().SetContent(prior)
			item := u.copyItem(tc.label, tc.text)
			if item.Label != tc.label || item.Disabled != tc.disabled {
				t.Fatalf("item label=%q disabled=%v, want %q disabled=%v", item.Label, item.Disabled, tc.label, tc.disabled)
			}
			item.Action()
			got := u.app.Clipboard().Content()
			want := prior
			if !tc.disabled {
				want = tc.text
			}
			if got != want {
				t.Fatalf("clipboard %q, want %q", got, want)
			}
		})
	}
}
