package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode"

	"github.com/local/lancartographer/internal/model"
	"github.com/local/lancartographer/internal/probe"
	"github.com/local/lancartographer/internal/scan"
)

// fakeDeps returns a deps seam with one local subnet and a scanRun that
// emits the given hosts (plus EventDone) and returns nil.
func fakeDeps(local []string, hosts ...model.Host) deps {
	var prefixes []netip.Prefix
	for _, l := range local {
		prefixes = append(prefixes, netip.MustParsePrefix(l))
	}
	return deps{
		localSubnets: func(bool) ([]netip.Prefix, error) { return prefixes, nil },
		scanRun: func(_ context.Context, target netip.Prefix, _ probe.Options, out chan<- scan.Event) error {
			for _, h := range hosts {
				if target.Contains(h.IP) {
					out <- scan.Event{Kind: scan.EventHostFound, Host: h}
				}
			}
			out <- scan.Event{Kind: scan.EventDone, Progress: 1}
			return nil
		},
		exportToFile: func(path string, hosts []model.Host, format string) error {
			f, err := os.Create(path)
			if err != nil {
				return err
			}
			defer f.Close()
			return json.NewEncoder(f).Encode(hosts)
		},
		needsConfirmation: func(target netip.Prefix, local []netip.Prefix) bool {
			for _, l := range local {
				if l.Bits() <= target.Bits() && l.Contains(target.Addr()) {
					return false
				}
			}
			return true
		},
	}
}

func runCLI(d deps, args ...string) (code int, stdout, stderr string) {
	var outBuf, errBuf bytes.Buffer
	code = run(args, &outBuf, &errBuf, d)
	return code, outBuf.String(), errBuf.String()
}

// failIfStartedDeps fails the test if discovery or scanning starts. Help
// and parse errors must return before either of those calls.
func failIfStartedDeps(t *testing.T) deps {
	t.Helper()
	return deps{
		localSubnets: func(bool) ([]netip.Prefix, error) {
			t.Fatal("discovery started")
			return nil, nil
		},
		scanRun: func(context.Context, netip.Prefix, probe.Options, chan<- scan.Event) error {
			t.Fatal("scan started")
			return nil
		},
		exportToFile: func(string, []model.Host, string) error {
			t.Fatal("export started")
			return nil
		},
		needsConfirmation: func(netip.Prefix, []netip.Prefix) bool {
			t.Fatal("authorization check started")
			return true
		},
	}
}

func TestHelpExits0(t *testing.T) {
	for _, args := range [][]string{
		{"--help"},
		{"-help"},
		{"-h"},
		{"--help", "--json", "-"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			code, stdout, stderr := runCLI(failIfStartedDeps(t), args...)
			if code != 0 || stdout != "" || !strings.Contains(stderr, "Usage of lancartographer:") {
				t.Fatalf("exit=%d stdout=%q stderr=%q, want exit 0, empty stdout, usage on stderr", code, stdout, stderr)
			}
		})
	}
}

func TestHelpParseErrorsStillExit2(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"unknown flag", []string{"--bogus"}, "flag provided but not defined"},
		{"missing range value", []string{"--range"}, "flag needs an argument"},
		{"missing json value", []string{"--json"}, "flag needs an argument"},
		{"invalid timeout", []string{"--timeout", "not-a-duration"}, "invalid value"},
		{"invalid concurrency", []string{"--concurrency", "abc"}, "invalid value"},
		{"positional help after terminator", []string{"--", "--help"}, "unexpected argument"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			code, stdout, stderr := runCLI(failIfStartedDeps(t), tc.args...)
			if code != 2 || stdout != "" || !strings.Contains(stderr, tc.want) {
				t.Fatalf("exit=%d stdout=%q stderr=%q, want exit 2 containing %q", code, stdout, stderr, tc.want)
			}
		})
	}
}

func TestUnknownFlagExits2(t *testing.T) {
	code, _, stderr := runCLI(fakeDeps([]string{"192.168.1.0/24"}), "--bogus")
	if code != 2 {
		t.Fatalf("exit = %d, want 2 (stderr %q)", code, stderr)
	}
}

func TestInvalidScanArgumentsStopBeforeDiscovery(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"bare CIDR", []string{"127.0.0.1/32"}, "unexpected argument"},
		{"stray word before flags", []string{"--range", "127.0.0.1/32", "extra", "--expect", "checks.json"}, "unexpected argument"},
		{"after terminator", []string{"--", "127.0.0.1/32"}, "unexpected argument"},
		{"empty range", []string{"--range", ""}, "invalid CIDR"},
		{"empty range with equals", []string{"--range="}, "invalid CIDR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := fakeDeps([]string{"192.0.2.0/24"})
			discovered := false
			list := d.localSubnets
			d.localSubnets = func(includeVirtual bool) ([]netip.Prefix, error) {
				discovered = true
				return list(includeVirtual)
			}
			code, stdout, stderr := runCLI(d, tc.args...)
			if code != 2 || discovered || stdout != "" || !strings.Contains(stderr, tc.want) {
				t.Fatalf("exit=%d discovered=%v stdout=%q stderr=%q", code, discovered, stdout, stderr)
			}
		})
	}
}

func TestBadCIDRExits2(t *testing.T) {
	code, _, stderr := runCLI(fakeDeps([]string{"192.168.1.0/24"}), "--range", "not-a-cidr")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr, "not-a-cidr") {
		t.Fatalf("stderr %q does not name the bad range", stderr)
	}
}

func TestBadPortsExits2(t *testing.T) {
	code, _, _ := runCLI(fakeDeps([]string{"192.168.1.0/24"}), "--ports", "abc")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
}

func TestNonPositiveTimeoutExits2(t *testing.T) {
	for _, timeout := range []string{"0s", "-1ms"} {
		d := fakeDeps([]string{"192.168.1.0/24"})
		scanned := false
		d.scanRun = func(context.Context, netip.Prefix, probe.Options, chan<- scan.Event) error {
			scanned = true
			return nil
		}
		code, _, stderr := runCLI(d, "--range", "192.168.1.0/24", "--timeout", timeout)
		if code != 2 || scanned || !strings.Contains(stderr, "--timeout must be greater than zero") {
			t.Fatalf("--timeout %s: exit=%d scanned=%v stderr=%q, want exit 2 before any scan", timeout, code, scanned, stderr)
		}
	}
}

func TestNoLocalInterfacesExits3(t *testing.T) {
	d := fakeDeps(nil) // no interfaces, no --range
	code, _, stderr := runCLI(d)
	if code != 3 {
		t.Fatalf("exit = %d, want 3", code)
	}
	if stderr == "" {
		t.Fatal("stderr should explain the missing interfaces")
	}
}

func TestUnsupportedTargetsFailBeforeScan(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"ipv6 without authorization", []string{"--range", "::1/128"}, "only IPv4"},
		{"ipv6 with authorization", []string{"--range", "::1/128", "--i-am-authorized"}, "only IPv4"},
		{"overbroad loopback", []string{"--range", "127.0.0.0/8", "--i-am-authorized"}, "range too large"},
		{"ipv4-mapped", []string{"--range", "::ffff:10.0.0.0/120"}, "IPv4-mapped"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := fakeDeps([]string{"192.168.1.0/24"})
			scanned := false
			d.scanRun = func(context.Context, netip.Prefix, probe.Options, chan<- scan.Event) error {
				scanned = true
				return nil
			}
			code, stdout, stderr := runCLI(d, tc.args...)
			if code != 2 || scanned || stdout != "" || !strings.Contains(stderr, tc.want) || strings.Contains(stderr, "Re-run with --i-am-authorized") {
				t.Fatalf("exit=%d scanned=%v stdout=%q stderr=%q", code, scanned, stdout, stderr)
			}
		})
	}
}

func TestUnsupportedLocalSubnetSkipsEarlierTargets(t *testing.T) {
	d := fakeDeps([]string{"192.168.1.0/24", "10.0.0.0/8"})
	var scanned []netip.Prefix
	d.scanRun = func(_ context.Context, target netip.Prefix, _ probe.Options, out chan<- scan.Event) error {
		scanned = append(scanned, target)
		out <- scan.Event{Kind: scan.EventDone, Progress: 1}
		return nil
	}
	code, stdout, stderr := runCLI(d)
	if code != 2 || len(scanned) != 0 || stdout != "" || !strings.Contains(stderr, "10.0.0.0/8") || !strings.Contains(stderr, "range too large") {
		t.Fatalf("exit=%d scanned=%v stdout=%q stderr=%q", code, scanned, stdout, stderr)
	}
}

func TestConfirmationRefusalExits2(t *testing.T) {
	d := fakeDeps([]string{"192.168.1.0/24"})
	code, _, stderr := runCLI(d, "--range", "203.0.113.0/24")
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr, "18 U.S.C. § 1030") {
		t.Fatalf("stderr %q lacks the authorization notice", stderr)
	}
	if !strings.Contains(stderr, "--i-am-authorized") {
		t.Fatalf("stderr %q lacks the override flag name", stderr)
	}
}

func TestConfirmationOverrideProceeds(t *testing.T) {
	h := model.Host{IP: netip.MustParseAddr("203.0.113.7"), Alive: true,
		Ports: []model.Port{{Number: 445, State: model.PortOpen, Service: "smb"}}}
	d := fakeDeps([]string{"192.168.1.0/24"}, h)
	code, stdout, _ := runCLI(d, "--range", "203.0.113.0/24", "--i-am-authorized")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(stdout, "203.0.113.7") || !strings.Contains(stdout, "445 open smb") {
		t.Fatalf("stdout missing host row:\n%s", stdout)
	}
}

func TestOmittedRangeScansLocalSubnets(t *testing.T) {
	h1 := model.Host{IP: netip.MustParseAddr("192.168.1.10"), Alive: true}
	h2 := model.Host{IP: netip.MustParseAddr("10.0.0.5"), Alive: true}
	d := fakeDeps([]string{"192.168.1.0/24", "10.0.0.0/24"}, h1, h2)
	// Local subnets are contained in local, so the fake gate passes both.
	code, stdout, _ := runCLI(d)
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	i10 := strings.Index(stdout, "192.168.1.10")
	i5 := strings.Index(stdout, "10.0.0.5")
	if i10 < 0 || i5 < 0 {
		t.Fatalf("stdout missing merged hosts:\n%s", stdout)
	}
	// Sorted by IP ascending: 10.0.0.5 before 192.168.1.10.
	if i5 > i10 {
		t.Fatalf("rows not sorted by IP ascending:\n%s", stdout)
	}
}

func TestSharesCellFormatting(t *testing.T) {
	denied := model.Host{IP: netip.MustParseAddr("192.168.1.20"), Alive: true,
		Shares: []model.Share{{Remark: "shares: access denied"}}}
	named := model.Host{IP: netip.MustParseAddr("192.168.1.21"), Alive: true,
		Shares: []model.Share{{Name: "DATA", Type: "disk", Remark: "Main share"}, {Name: "IPC$", Type: "ipc"}}}
	d := fakeDeps([]string{"192.168.1.0/24"}, denied, named)
	code, stdout, _ := runCLI(d, "--range", "192.168.1.0/24")
	if code != 0 {
		t.Fatalf("exit = %d, want 0", code)
	}
	if !strings.Contains(stdout, "shares: access denied") {
		t.Fatalf("stdout missing denial cell:\n%s", stdout)
	}
	if !strings.Contains(stdout, "DATA(disk):Main share, IPC$(ipc)") {
		t.Fatalf("stdout missing named-share cell:\n%s", stdout)
	}
}

func TestSharesCellUsesDenialHelper(t *testing.T) {
	if got := sharesCell(model.Host{Shares: []model.Share{{Remark: model.SharesAccessDenied}}}); got != model.SharesAccessDenied {
		t.Errorf("denial = %q, want %q", got, model.SharesAccessDenied)
	}
	if got := sharesCell(model.Host{}); got != "" {
		t.Errorf("empty = %q, want empty", got)
	}
	if got := sharesCell(model.Host{Shares: []model.Share{{Remark: "other"}}}); got != "" {
		t.Errorf("nameless non-denial = %q, want empty", got)
	}
	mixed := model.Host{Shares: []model.Share{
		{Remark: model.SharesAccessDenied},
		{Name: "DATA", Type: "disk"},
	}}
	if got := sharesCell(mixed); got != "DATA(disk)" {
		t.Errorf("mixed = %q, want named share only", got)
	}
}

func TestJSONExportRoundTrip(t *testing.T) {
	h := model.Host{IP: netip.MustParseAddr("192.168.1.30"), Alive: true, Name: "box"}
	d := fakeDeps([]string{"192.168.1.0/24"}, h)
	path := filepath.Join(t.TempDir(), "out.json")
	code, _, stderr := runCLI(d, "--range", "192.168.1.0/24", "--json", path)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr %q)", code, stderr)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read json: %v", err)
	}
	var hosts []model.Host
	if err := json.Unmarshal(data, &hosts); err != nil {
		t.Fatalf("json not parseable: %v", err)
	}
	if len(hosts) != 1 || hosts[0].IP != h.IP {
		t.Fatalf("round trip mismatch: %+v", hosts)
	}
}

func TestTableSanitizesControlsWithoutChangingExport(t *testing.T) {
	raw := "café東京\x1b[2J\r\n\t\x00\x7f\u0085\u009b"
	h := model.Host{
		IP: netip.MustParseAddr("192.168.1.30"), Name: raw, MAC: raw, Vendor: raw,
		Ports:  []model.Port{{Number: 445, State: model.PortOpen, Service: raw}},
		Shares: []model.Share{{Name: raw, Type: raw, Remark: raw}},
	}
	path := filepath.Join(t.TempDir(), "out.json")
	code, stdout, stderr := runCLI(fakeDeps([]string{"192.168.1.0/24"}, h), "--json", path)
	if code != 0 {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	for _, r := range stdout {
		if unicode.IsControl(r) && r != '\n' {
			t.Fatalf("table contains control %U: %q", r, stdout)
		}
	}
	if strings.Count(stdout, "\n") != 2 {
		t.Fatalf("expected header and one host row: %q", stdout)
	}
	if got := strings.Count(stdout, "café東京�[2J�������"); got != 7 {
		t.Fatalf("expected seven sanitized values preserving Unicode, got %d: %q", got, stdout)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var hosts []model.Host
	if err := json.Unmarshal(data, &hosts); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(hosts, []model.Host{h}) {
		t.Fatalf("display changed exported host: %+v", hosts)
	}
}

func TestJSONExportFailureExits2(t *testing.T) {
	d := fakeDeps([]string{"192.168.1.0/24"})
	d.exportToFile = func(string, []model.Host, string) error { return fmt.Errorf("disk full") }
	code, _, stderr := runCLI(d, "--range", "192.168.1.0/24", "--json", filepath.Join(t.TempDir(), "x.json"))
	if code != 2 {
		t.Fatalf("exit = %d, want 2", code)
	}
	if !strings.Contains(stderr, "disk full") {
		t.Fatalf("stderr %q lacks the export error", stderr)
	}
}

func TestJSONStdout(t *testing.T) {
	h := model.Host{IP: netip.MustParseAddr("192.168.1.30"), Alive: true, Name: "dev\nserver\x1b"}
	for _, hosts := range [][]model.Host{{h}, {}} {
		d := fakeDeps([]string{"192.168.1.0/24"}, hosts...)
		d.exportToFile = func(string, []model.Host, string) error {
			t.Fatal("stdout mode attempted a file export")
			return nil
		}
		code, stdout, stderr := runCLI(d, "--json", "-")
		var got []model.Host
		if code != 0 || stderr != "" || json.Unmarshal([]byte(stdout), &got) != nil || !reflect.DeepEqual(got, hosts) {
			t.Fatalf("exit=%d stdout=%q stderr=%q hosts=%+v", code, stdout, stderr, got)
		}
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, fmt.Errorf("output unavailable") }

func TestJSONStdoutFailure(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"--json", "-"}, failedWriter{}, &stderr, fakeDeps([]string{"192.168.1.0/24"}))
	if code != 2 || !strings.Contains(stderr.String(), "output unavailable") {
		t.Fatalf("exit=%d stderr=%q", code, stderr.String())
	}
}

func TestTableStdoutFailure(t *testing.T) {
	h := model.Host{IP: netip.MustParseAddr("192.168.1.10"), Alive: true, Name: "printer"}
	d := fakeDeps([]string{"192.168.1.0/24"}, h)
	exported := false
	d.exportToFile = func(string, []model.Host, string) error {
		exported = true
		return nil
	}
	dir := t.TempDir()
	expectPath := filepath.Join(dir, "expect.json")
	if err := os.WriteFile(expectPath, []byte(`{"version":1,"hosts":[{"ip":"192.168.1.10","absent":true}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var stderr bytes.Buffer
	code := run([]string{
		"--range", "192.168.1.0/24",
		"--json", filepath.Join(dir, "out.json"),
		"--expect", expectPath,
	}, failedWriter{}, &stderr, d)
	msg := stderr.String()
	if code != 2 || exported || strings.Contains(msg, "EXPECT") || !strings.Contains(msg, "table stdout failed: output unavailable") {
		t.Fatalf("exit=%d exported=%v stderr=%q", code, exported, msg)
	}
	if _, err := os.Stat(filepath.Join(dir, "out.json")); !os.IsNotExist(err) {
		t.Fatalf("json export stat: %v", err)
	}
}

func TestTableStdoutFullDevice(t *testing.T) {
	stdout, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { stdout.Close() })
	port := strconv.Itoa(httpFixture(t))
	var stderr bytes.Buffer
	code := Run([]string{
		"--range", "127.0.0.1/32",
		"--ports", port,
		"--timeout", "200ms",
		"--i-am-authorized",
	}, stdout, &stderr)
	msg := stderr.String()
	if code != 2 || !strings.Contains(msg, "table stdout failed") || !strings.Contains(msg, "no space left on device") {
		t.Fatalf("exit=%d stderr=%q", code, msg)
	}
}

func TestJSONStdoutScanFailure(t *testing.T) {
	d := fakeDeps([]string{"192.168.1.0/24"})
	d.scanRun = func(context.Context, netip.Prefix, probe.Options, chan<- scan.Event) error {
		return fmt.Errorf("scan unavailable")
	}
	code, stdout, stderr := runCLI(d, "--json", "-")
	if code != 2 || stdout != "" || !strings.Contains(stderr, "scan unavailable") {
		t.Fatalf("exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

// httpFixture serves a minimal HTTP/1.0 response on an ephemeral 127.0.0.1
// port and returns the port.
func httpFixture(t *testing.T) int {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				buf := make([]byte, 512)
				c.SetDeadline(time.Now().Add(2 * time.Second))
				if _, err := c.Read(buf); err != nil {
					return
				}
				fmt.Fprintf(c, "HTTP/1.0 200 OK\r\nContent-Length: 0\r\n\r\n")
			}(conn)
		}
	}()
	return ln.Addr().(*net.TCPAddr).Port
}

// TestLoopbackEndToEnd drives the REAL engine via Run on loopback. Liveness
// also dials the selected ports, so the fixture alone keeps 127.0.0.1 alive.
func TestLoopbackEndToEnd(t *testing.T) {
	port := strconv.Itoa(httpFixture(t))

	var outBuf, errBuf bytes.Buffer
	code := Run([]string{
		"--range", "127.0.0.1/32",
		"--ports", port,
		"--timeout", "200ms",
		"--i-am-authorized",
	}, &outBuf, &errBuf)
	if code != 0 {
		t.Fatalf("exit = %d, want 0 (stderr %q)", code, errBuf.String())
	}
	stdout := outBuf.String()
	if !strings.Contains(stdout, "127.0.0.1") {
		t.Fatalf("stdout missing host IP:\n%s", stdout)
	}
	if !strings.Contains(strings.ToLower(stdout), port+" open web") {
		t.Fatalf("stdout missing open web port:\n%s", stdout)
	}
}
