package macdiag

import (
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

const helperFlag = "macdiag-run-helper"

func TestMain(m *testing.M) {
	if payload := helperPayload(); payload != nil {
		os.Exit(runHelper(payload))
	}
	os.Exit(m.Run())
}

func helperPayload() []string {
	for i, arg := range os.Args {
		if arg == helperFlag {
			return os.Args[i+1:]
		}
	}
	return nil
}

func runHelper(payload []string) int {
	if len(payload) == 0 {
		return 2
	}
	switch payload[0] {
	case "sleep":
		d, err := time.ParseDuration(payload[1])
		if err != nil {
			return 2
		}
		time.Sleep(d)
		return 0
	case "exit":
		code, err := strconv.Atoi(payload[1])
		if err != nil {
			return 2
		}
		return code
	case "stdout":
		_, _ = os.Stdout.WriteString(payload[1])
		return 0
	case "flood":
		n, err := strconv.Atoi(payload[1])
		if err != nil {
			return 2
		}
		stream := os.Stdout
		if len(payload) > 2 && payload[2] == "stderr" {
			stream = os.Stderr
		}
		_, _ = stream.Write(bytes.Repeat([]byte("x"), n))
		return 0
	case "mark":
		if err := os.WriteFile(payload[1], []byte("started"), 0o600); err != nil {
			return 2
		}
		return 0
	default:
		return 2
	}
}

func helperCommand(payload ...string) (string, []string) {
	args := append([]string{"-test.run=^$", "--", helperFlag}, payload...)
	return os.Args[0], args
}

func TestRunRejectsNonPositiveTimeout(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "started")
	path, args := helperCommand("mark", marker)
	for _, timeout := range []time.Duration{0, -time.Second} {
		stdout, stderr, err := Run(t.Context(), timeout, 1024, path, args...)
		if !errors.Is(err, ErrInvalidTimeout) {
			t.Fatalf("timeout %s: err = %v, want %v", timeout, err, ErrInvalidTimeout)
		}
		if stdout != nil || stderr != nil {
			t.Fatalf("timeout %s returned output", timeout)
		}
		if _, statErr := os.Stat(marker); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("timeout %s started a subprocess", timeout)
		}
	}
}

func TestRunMissingBinary(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing-helper")
	_, _, err := Run(t.Context(), 5*time.Second, 1024, missing)
	if !errors.Is(err, ErrMissingBinary) || !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("missing binary = %v", err)
	}
}

func TestRunTimeout(t *testing.T) {
	path, args := helperCommand("sleep", "10s")
	started := time.Now()
	_, _, err := Run(t.Context(), 100*time.Millisecond, 1024, path, args...)
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timeout = %v", err)
	}
	if errors.Is(err, ErrOutputLimit) {
		t.Fatal("timeout reported as output limit")
	}
	if time.Since(started) > 3*time.Second {
		t.Fatal("timed-out helper was not reaped promptly")
	}
}

func TestRunParentDeadlineBeatsLongerTimeout(t *testing.T) {
	path, args := helperCommand("sleep", "10s")
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	started := time.Now()
	_, _, err := Run(ctx, 45*time.Second, 1024, path, args...)
	if !errors.Is(err, ErrTimeout) || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("parent deadline = %v", err)
	}
	if errors.Is(err, ErrOutputLimit) {
		t.Fatal("parent deadline reported as output limit")
	}
	if time.Since(started) > 3*time.Second {
		t.Fatal("parent deadline was not reaped promptly")
	}
}

func TestRunParentCancel(t *testing.T) {
	path, args := helperCommand("sleep", "10s")
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	go func() {
		_, _, err := Run(ctx, 5*time.Second, 1024, path, args...)
		done <- err
	}()
	time.Sleep(50 * time.Millisecond)
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("cancel = %v", err)
		}
		if errors.Is(err, ErrOutputLimit) {
			t.Fatal("cancel reported as output limit")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("cancelled helper was not reaped promptly")
	}
}

func TestRunParentCancelPrecedesOutputLimit(t *testing.T) {
	path, args := helperCommand("flood", "8192", "stdout")
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, _, err := Run(ctx, 5*time.Second, 1024, path, args...)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled parent = %v", err)
	}
	if errors.Is(err, ErrOutputLimit) {
		t.Fatal("parent cancellation lost to output limit")
	}
}

func TestRunNonZeroExit(t *testing.T) {
	for _, code := range []int{1, 2} {
		path, args := helperCommand("exit", strconv.Itoa(code))
		_, _, err := Run(t.Context(), 5*time.Second, 1024, path, args...)
		var typed *ExitError
		var exit *exec.ExitError
		if !errors.As(err, &typed) || !errors.As(err, &exit) || exit.ExitCode() != code {
			t.Fatalf("exit %d = %v", code, err)
		}
	}
}

func TestRunOutputLimit(t *testing.T) {
	for _, stream := range []string{"stdout", "stderr"} {
		path, args := helperCommand("flood", "8192", stream)
		_, _, err := Run(t.Context(), 5*time.Second, 1024, path, args...)
		if !errors.Is(err, ErrOutputLimit) {
			t.Fatalf("%s overflow = %v", stream, err)
		}
	}
}

func TestRunSuccess(t *testing.T) {
	path, args := helperCommand("stdout", "ok")
	stdout, stderr, err := Run(t.Context(), 5*time.Second, 1024, path, args...)
	if err != nil || string(stdout) != "ok" || len(stderr) != 0 {
		t.Fatalf("success stdout=%q stderr=%q err=%v", stdout, stderr, err)
	}
}
