package probe

import (
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// refusalRetryWindow is how long Windows keeps retrying a refused SYN before
// it reports the refusal (see connect in Go's net/fd_windows.go).
const refusalRetryWindow = 2 * time.Second

// sioTCPInitialRTO and tcpInitialRTOParameters mirror mstcpip.h; x/sys/windows
// does not define them.
const sioTCPInitialRTO = windows.IOC_IN | windows.IOC_VENDOR | 17

type tcpInitialRTOParameters struct {
	rtt                   uint16
	maxSynRetransmissions uint8
}

// ReportRefusal returns a net.Dialer.Control function that makes a refused
// connection fail at once instead of after refusalRetryWindow. It returns nil
// for longer timeouts, which see the refusal anyway and can use the SYN retries.
func ReportRefusal(timeout time.Duration) func(network, address string, c syscall.RawConn) error {
	if timeout > refusalRetryWindow {
		return nil
	}
	return func(_, _ string, c syscall.RawConn) error {
		return c.Control(func(fd uintptr) {
			// TCP_INITIAL_RTO_UNSPECIFIED_RTT, TCP_INITIAL_RTO_NO_SYN_RETRANSMISSIONS
			params := tcpInitialRTOParameters{rtt: 0xFFFF, maxSynRetransmissions: 0xFE}
			var n uint32
			// Best effort: without it a refusal only looks like a timeout.
			_ = windows.WSAIoctl(windows.Handle(fd), sioTCPInitialRTO, (*byte)(unsafe.Pointer(&params)), uint32(unsafe.Sizeof(params)), nil, 0, &n, nil, 0)
		})
	}
}
