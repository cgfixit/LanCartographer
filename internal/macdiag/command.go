package macdiag

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"
)

var (
	ErrOutputLimit    = errors.New("diagnostic output limit exceeded")
	ErrInvalidTimeout = errors.New("diagnostic command timeout must be positive")
	ErrMissingBinary  = errors.New("diagnostic helper binary is missing")
	ErrTimeout        = errors.New("diagnostic helper timed out")
)

// ExitError is a helper that finished with a non-zero status.
type ExitError struct {
	err *exec.ExitError
}

func (e *ExitError) Error() string {
	if e == nil || e.err == nil {
		return "diagnostic helper exited with a non-zero status"
	}
	return e.err.Error()
}

func (e *ExitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.err
}

type output struct {
	data   bytes.Buffer
	limit  int
	cancel context.CancelFunc
}

func (b *output) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.data.Len() {
		b.cancel()
		return 0, ErrOutputLimit
	}
	return b.data.Write(p)
}

// Run waits for an app-owned helper and bounds each output stream separately.
// timeout must be positive; a zero or negative value is rejected before any
// subprocess starts. Parent cancellation and deadlines take precedence over
// ErrOutputLimit.
func Run(parent context.Context, timeout time.Duration, limit int, path string, args ...string) (stdout, stderr []byte, err error) {
	if timeout <= 0 {
		return nil, nil, ErrInvalidTimeout
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	out, warnings := &output{limit: limit, cancel: cancel}, &output{limit: limit, cancel: cancel}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LC_ALL=C"}
	cmd.Stdout, cmd.Stderr = out, warnings
	cmd.WaitDelay = 500 * time.Millisecond
	err = cmd.Run()
	switch {
	case parent.Err() != nil:
		return nil, nil, wrapParentError(parent.Err())
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return nil, nil, fmt.Errorf("%w: %w", ErrTimeout, context.DeadlineExceeded)
	case ctx.Err() != nil:
		return nil, nil, ErrOutputLimit
	default:
		return out.data.Bytes(), warnings.data.Bytes(), wrapRunError(err)
	}
}

func wrapParentError(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrTimeout, err)
	}
	return err
}

func wrapRunError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, os.ErrNotExist) || errors.Is(err, exec.ErrNotFound) {
		// Windows reports a missing absolute helper as exec.ErrNotFound
		// ("executable file not found in %PATH%"), which does not match
		// os.ErrNotExist. Callers still key off os.ErrNotExist.
		return fmt.Errorf("%w: %w: %w", ErrMissingBinary, os.ErrNotExist, err)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return &ExitError{err: exit}
	}
	return err
}
