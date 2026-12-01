// Package version is the single app version. The GUI, the macOS bundle,
// and the Windows version resource must match it.
package version

// Current is the user-visible app version.
const Current = "0.1.0"

// Windows is the four-part form required by a Windows version resource.
func Windows() string {
	return Current + ".0"
}
