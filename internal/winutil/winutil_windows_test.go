//go:build windows

package winutil

import "testing"

func TestIsElevatedQueriesProcessToken(t *testing.T) {
	// Hosted Windows CI is unelevated. The call must use the process token
	// and treat a failed query as not elevated.
	if IsElevated() {
		t.Fatal("process token is elevated")
	}
}
