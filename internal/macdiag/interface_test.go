package macdiag

import "testing"

func TestValidDiagnosticInterface(t *testing.T) {
	for _, name := range []string{"en0", "en1", "utun0", "bridge100", "ABCDEFGHIJKLMNO"} {
		if !ValidDiagnosticInterface(name) {
			t.Fatalf("valid interface %q rejected", name)
		}
	}
	for _, name := range []string{"", "en0.1", "en 0", "en0/1", "-en0", "ABCDEFGHIJKLMNOP", "en0\n"} {
		if ValidDiagnosticInterface(name) {
			t.Fatalf("invalid interface %q accepted", name)
		}
	}
}
