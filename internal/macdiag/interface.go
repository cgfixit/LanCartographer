package macdiag

// ValidDiagnosticInterface reports whether name is a 1–15 character
// alphanumeric interface identifier safe to pass as helper argv.
func ValidDiagnosticInterface(name string) bool {
	if len(name) == 0 || len(name) > 15 {
		return false
	}
	for _, c := range name {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
			return false
		}
	}
	return true
}
