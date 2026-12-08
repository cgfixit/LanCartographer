package winutil

import (
	"bytes"
	"context"
	"errors"
	"os/exec"
	"time"
)

var errOutputLimit = errors.New("helper output limit exceeded")

// boundedOutput collects a helper's stdout and stderr in one buffer and
// stops the helper once a write would pass limit.
type boundedOutput struct {
	buf      bytes.Buffer
	limit    int
	cancel   context.CancelFunc
	exceeded bool
}

func (b *boundedOutput) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.buf.Len() {
		b.exceeded = true
		b.cancel()
		return 0, errOutputLimit
	}
	return b.buf.Write(p)
}

// runBounded is CombinedOutput with a byte cap: past limit it kills the
// helper and returns errOutputLimit. It keeps the inherited environment
// because smbutil reads the user's nsmb.conf through HOME; macdiag.Run
// replaces the environment, so it is not used here.
func runBounded(parent context.Context, limit int, path string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	out := &boundedOutput{limit: limit, cancel: cancel}
	cmd := exec.CommandContext(ctx, path, args...)
	// One comparable writer for both streams: os/exec then uses a single
	// pipe and never calls Write concurrently.
	cmd.Stdout, cmd.Stderr = out, out
	cmd.WaitDelay = 500 * time.Millisecond
	err := cmd.Run()
	if out.exceeded {
		return nil, errOutputLimit
	}
	return out.buf.Bytes(), err
}
