//go:build windows

package winutil

import "testing"

func TestIsElevatedQueriesProcessToken(t *testing.T) {
	// The result follows this process token. Hosted Windows runners are
	// elevated, so the check is that the query is stable, not that it is false.
	first := IsElevated()
	if second := IsElevated(); second != first {
		t.Fatalf("elevation flipped from %v to %v", first, second)
	}
}
