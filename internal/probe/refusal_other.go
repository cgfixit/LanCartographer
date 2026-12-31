//go:build !windows

package probe

import (
	"syscall"
	"time"
)

// ReportRefusal returns nil: only Windows delays a refused connection.
func ReportRefusal(time.Duration) func(network, address string, c syscall.RawConn) error { return nil }
