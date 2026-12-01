//go:build !windows

package winutil

import "errors"

// IsElevated is meaningful only on Windows, where it gates the Elevate
// button and the ARP elevation hint. macOS runs unelevated by design, so
// every other platform reports false.
func IsElevated() bool {
	return false
}

// RelaunchElevated is implemented only on Windows; elsewhere it reports
// that elevation is unsupported.
func RelaunchElevated() error {
	return errors.New("winutil: elevation relaunch is only supported on Windows")
}
