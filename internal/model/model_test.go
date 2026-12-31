package model

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"net/netip"
	"reflect"
	"strings"
	"testing"
	"time"
)

func testHost() Host {
	return Host{
		IP:       netip.MustParseAddr("192.168.1.50"),
		Alive:    true,
		FoundVia: "arp",
		Name:     "fileserv",
		MAC:      "aa:bb:cc:dd:ee:ff",
		Vendor:   "Dell Inc.",
		Ports: []Port{
			{Number: 80, State: "open", Service: "http", Title: "nginx"},
			{Number: 445, State: "open", Service: "smb"},
			{Number: 22, State: "closed", Service: "ssh"},
		},
		Shares: []Share{
			{Name: "DATA", Type: "disk", Remark: "main", UNC: `\\192.168.1.50\DATA`},
			{Name: "print$", Type: "print", UNC: `\\192.168.1.50\print$`},
		},
	}
}

func TestOpenPortsSummary(t *testing.T) {
	h := testHost()
	got := h.OpenPortsSummary()
	want := "80 open http, 445 open smb"
	if got != want {
		t.Errorf("OpenPortsSummary() = %q, want %q", got, want)
	}

	empty := Host{Ports: []Port{{Number: 22, State: "closed", Service: "ssh"}}}
	if got := empty.OpenPortsSummary(); got != "" {
		t.Errorf("OpenPortsSummary() with no open ports = %q, want %q", got, "")
	}
}

func TestSharesAccessDenied(t *testing.T) {
	if SharesAccessDenied != "shares: access denied" {
		t.Errorf("SharesAccessDenied = %q, want wire value %q", SharesAccessDenied, "shares: access denied")
	}
	if !IsSharesAccessDenied(Share{Remark: SharesAccessDenied}) {
		t.Error("IsSharesAccessDenied() = false, want true for the synthetic denial record")
	}
	if !IsSharesAccessDenied(Share{Remark: SharesAccessDenied, Type: "disk", UNC: `\\host\x`}) {
		t.Error("IsSharesAccessDenied() = false, want true when Type or UNC is set")
	}
	if IsSharesAccessDenied(Share{Name: "IPC$", Remark: SharesAccessDenied}) {
		t.Error("IsSharesAccessDenied() = true, want false when Name is set")
	}
	if IsSharesAccessDenied(Share{Remark: "other"}) {
		t.Error("IsSharesAccessDenied() = true, want false for a different remark")
	}
	if IsSharesAccessDenied(Share{}) {
		t.Error("IsSharesAccessDenied() = true, want false for an empty share")
	}
}

func TestSharesSummary(t *testing.T) {
	h := testHost()
	got := h.SharesSummary()
	want := `2 shares (first \\192.168.1.50\DATA)`
	if got != want {
		t.Errorf("SharesSummary() = %q, want %q", got, want)
	}

	empty := Host{}
	if got := empty.SharesSummary(); got != "0 shares" {
		t.Errorf("SharesSummary() with no shares = %q, want %q", got, "0 shares")
	}
	denied := Host{Shares: []Share{{Remark: "shares: access denied"}}}
	if got := denied.SharesSummary(); got != "shares: access denied" {
		t.Errorf("SharesSummary() with access denied = %q", got)
	}
	named := Host{Shares: []Share{{Name: "DATA", Remark: SharesAccessDenied, UNC: `\\h\DATA`}}}
	if got := named.SharesSummary(); got == SharesAccessDenied {
		t.Errorf("SharesSummary() treated a named share as access denied: %q", got)
	}
}

func TestHasRDP(t *testing.T) {
	h := testHost()
	if h.HasRDP() {
		t.Error("HasRDP() = true, want false")
	}
	rdp := Host{Ports: []Port{{Number: 3389, State: "open", Service: "ms-wbt-server"}}}
	if !rdp.HasRDP() {
		t.Error("HasRDP() = false, want true (port 3389 open)")
	}
}

func TestWriteJSONRoundTrip(t *testing.T) {
	hosts := []Host{testHost()}
	var buf bytes.Buffer
	if err := WriteJSON(&buf, hosts); err != nil {
		t.Fatalf("WriteJSON: %v", err)
	}
	var back []Host
	if err := json.Unmarshal(buf.Bytes(), &back); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}
	if !reflect.DeepEqual(back, hosts) {
		t.Errorf("round trip mismatch:\n got %+v\nwant %+v", back, hosts)
	}
}

func TestWriteCSV(t *testing.T) {
	hosts := []Host{testHost()}
	var buf bytes.Buffer
	if err := WriteCSV(&buf, hosts); err != nil {
		t.Fatalf("WriteCSV: %v", err)
	}
	out := buf.String()

	r := csv.NewReader(strings.NewReader(out))
	rows, err := r.ReadAll()
	if err != nil {
		t.Fatalf("csv.ReadAll: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2 (header + 1 host)", len(rows))
	}
	header := strings.Join(rows[0], ",")
	wantHeader := "ip,alive,name,mac,vendor,found_via,ports,shares"
	if header != wantHeader {
		t.Errorf("header = %q, want %q", header, wantHeader)
	}
	row := rows[1]
	if row[6] != "80 open http, 445 open smb" {
		t.Errorf("ports field = %q", row[6])
	}
	if row[7] != `2 shares (first \\192.168.1.50\DATA)` {
		t.Errorf("shares field = %q", row[7])
	}
	if !strings.Contains(out, `\\192.168.1.50\DATA`) {
		t.Errorf("CSV output does not contain UNC: %q", out)
	}
	// Ports field contains commas and must be quoted in raw output.
	if !strings.Contains(out, `"80 open http, 445 open smb"`) {
		t.Errorf("ports field not quoted in raw output: %q", out)
	}
}

func TestWriteCSV_FormulaLikeText(t *testing.T) {
	cases := []struct {
		value string
		want  string
	}{
		{"=1+1", "'=1+1"},
		{"+1+1", "'+1+1"},
		{"-1+1", "'-1+1"},
		{"@SUM(1,1)", "'@SUM(1,1)"},
		{" \t=1+1", "' \t=1+1"},
		{"\r\n=1+1", "'\n=1+1"}, // encoding/csv normalizes CRLF when reading.
		{"\tdevice", "'\tdevice"},
		{"＝1+1", "'＝1+1"},
		{"＋1+1", "'＋1+1"},
		{"－1+1", "'－1+1"},
		{"＠SUM(1,1)", "'＠SUM(1,1)"},
		{"device", "device"},
		{"normal,\"quoted\"", "normal,\"quoted\""},
		{"", ""},
	}
	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			h := testHost()
			h.Name, h.MAC, h.Vendor, h.FoundVia = tc.value, tc.value, tc.value, tc.value
			var buf bytes.Buffer
			if err := WriteCSV(&buf, []Host{h}); err != nil {
				t.Fatal(err)
			}
			rows, err := csv.NewReader(&buf).ReadAll()
			if err != nil || len(rows) != 2 || len(rows[1]) != len(csvHeader) {
				t.Fatalf("CSV structure: %v, %v", rows, err)
			}
			for _, col := range []int{2, 3, 4, 5} {
				if got := rows[1][col]; got != tc.want {
					t.Errorf("column %s = %q, want %q", csvHeader[col], got, tc.want)
				}
			}
			buf.Reset()
			if err := WriteJSON(&buf, []Host{h}); err != nil {
				t.Fatal(err)
			}
			var back []Host
			if err := json.Unmarshal(buf.Bytes(), &back); err != nil || !reflect.DeepEqual(back, []Host{h}) {
				t.Fatalf("JSON changed raw values: %s, %v", buf.String(), err)
			}
		})
	}
}

func TestPortCertSummaryAndJSON(t *testing.T) {
	now := time.Date(2026, 11, 20, 12, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		expires string
		trusted bool
		want    string
	}{
		{"", true, ""},
		{"not a time", true, ""},
		{"2027-12-25T18:34:12Z", true, "certificate expires 2027-12-25"},
		{"2027-12-25T18:34:12Z", false, "certificate expires 2027-12-25, not trusted"},
		{"2026-11-30T12:00:00Z", true, "certificate expires 2026-11-30 (10 days)"},
		{"2026-11-20T18:00:00Z", false, "certificate expires 2026-11-20 (0 days), not trusted"},
		{"2025-01-01T00:00:00Z", false, "certificate expired 2025-01-01, not trusted"},
	} {
		if got := (Port{CertExpires: tc.expires, CertTrusted: tc.trusted}).CertSummary(now); got != tc.want {
			t.Errorf("CertSummary(%q, %v) = %q, want %q", tc.expires, tc.trusted, got, tc.want)
		}
	}
	// A port with no certificate keeps its earlier JSON shape exactly.
	plain, err := json.Marshal(Port{Number: 80, State: PortOpen, Service: "Web", Title: "t"})
	if err != nil || string(plain) != `{"Number":80,"State":"open","Service":"Web","Title":"t"}` {
		t.Fatalf("port JSON changed for a port without a certificate: %s %v", plain, err)
	}
}
