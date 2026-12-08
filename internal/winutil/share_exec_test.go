package winutil

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"testing"
	"time"
)

// TestRunBoundedHelper is the child process for the runBounded tests. It
// does nothing unless the parent test sets WINUTIL_BOUNDED_HELPER.
func TestRunBoundedHelper(t *testing.T) {
	switch os.Getenv("WINUTIL_BOUNDED_HELPER") {
	case "flood":
		chunk := bytes.Repeat([]byte("x"), 4096)
		for {
			if _, err := os.Stdout.Write(chunk); err != nil {
				os.Exit(0)
			}
		}
	case "fail":
		fmt.Fprint(os.Stdout, "partial\n")
		fmt.Fprint(os.Stderr, "smbutil: server rejected the authentication\n")
		os.Exit(77)
	}
}

func runHelper(t *testing.T, mode string, limit int) ([]byte, error) {
	t.Helper()
	t.Setenv("WINUTIL_BOUNDED_HELPER", mode)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	out, err := runBounded(ctx, limit, os.Args[0], "-test.run=^TestRunBoundedHelper$")
	if ctx.Err() != nil {
		t.Fatalf("helper %q outlived the test deadline: %v", mode, ctx.Err())
	}
	return out, err
}

func TestRunBoundedStopsAtLimit(t *testing.T) {
	out, err := runHelper(t, "flood", 64<<10)
	if !errors.Is(err, errOutputLimit) || out != nil {
		t.Fatalf("runBounded(flood) = %d bytes, %v; want nil, errOutputLimit", len(out), err)
	}
}

func TestRunBoundedKeepsBothStreamsOnFailure(t *testing.T) {
	out, err := runHelper(t, "fail", 64<<10)
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 77 {
		t.Fatalf("runBounded(fail) err = %v, want exit status 77", err)
	}
	for _, want := range []string{"partial", "server rejected the authentication"} {
		if !bytes.Contains(out, []byte(want)) {
			t.Fatalf("runBounded(fail) output %q lacks %q", out, want)
		}
	}
}
