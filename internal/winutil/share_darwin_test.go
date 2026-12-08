//go:build darwin

package winutil

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestNetShareEnumCancelReapsSMBUtil runs NetShareEnum against an owned
// fixture in place of /usr/bin/smbutil and checks that cancellation stops
// and reaps the helper instead of waiting out the five-second timeout.
func TestNetShareEnumCancelReapsSMBUtil(t *testing.T) {
	dir := t.TempDir()
	marker := filepath.Join(dir, "pid")
	fixture := filepath.Join(dir, "smbutil")
	script := "#!/bin/sh\nprintf '%s\\n' \"$$\" > \"$LAN_TEST_SMB_PID\"\nexec /bin/sleep 30\n"
	if err := os.WriteFile(fixture, []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LAN_TEST_SMB_PID", marker)
	saved := smbutilPath
	smbutilPath = fixture
	t.Cleanup(func() { smbutilPath = saved })

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	type result struct {
		shares []ShareInfo1
		err    error
	}
	done := make(chan result, 1)
	go func() {
		shares, err := NetShareEnum(ctx, "127.0.0.1")
		done <- result{shares, err}
	}()

	var pid int
	for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		if data, err := os.ReadFile(marker); err == nil {
			if pid, _ = strconv.Atoi(strings.TrimSpace(string(data))); pid > 0 {
				break
			}
		}
	}
	if pid <= 0 {
		t.Fatal("owned smbutil fixture did not start")
	}
	cancel()
	select {
	case r := <-done:
		if !errors.Is(r.err, context.Canceled) || r.shares != nil {
			t.Fatalf("NetShareEnum = %v, %v; want nil, context.Canceled", r.shares, r.err)
		}
	case <-time.After(time.Second):
		t.Fatal("NetShareEnum did not return within one second of cancellation")
	}
	if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
		t.Errorf("smbutil fixture PID %d was not reaped: %v", pid, err)
	}
}
