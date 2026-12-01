package version

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestVersionSourcesAgree(t *testing.T) {
	root := moduleRoot(t)
	if Current != "0.1.0" || Windows() != "0.1.0.0" {
		t.Fatalf("version = %s windows = %s", Current, Windows())
	}
	gui := string(read(t, filepath.Join(root, "internal/gui/gui.go")))
	if !strings.Contains(gui, "const Version = version.Current") {
		t.Fatal("GUI version is not version.Current")
	}
	manifest := string(read(t, filepath.Join(root, "cmd/lancartographer/app.manifest")))
	if !strings.Contains(manifest, `version="`+Windows()+`" processorArchitecture="*" name="LanCartographer"`) {
		t.Fatal("Windows manifest assembly identity is not " + Windows())
	}
	plist := string(read(t, filepath.Join(root, "build/macos/Info.plist")))
	for _, key := range []string{"CFBundleShortVersionString", "CFBundleVersion"} {
		needle := "<key>" + key + "</key><string>" + Current + "</string>"
		if !strings.Contains(plist, needle) {
			t.Errorf("Info.plist %s is not %s", key, Current)
		}
	}
	var info struct {
		FixedFileInfo struct {
			FileVersion    quad `json:"FileVersion"`
			ProductVersion quad `json:"ProductVersion"`
		} `json:"FixedFileInfo"`
		StringFileInfo struct {
			FileVersion    string `json:"FileVersion"`
			ProductVersion string `json:"ProductVersion"`
		} `json:"StringFileInfo"`
	}
	if err := json.Unmarshal(read(t, filepath.Join(root, "versioninfo.json")), &info); err != nil {
		t.Fatal(err)
	}
	if info.StringFileInfo.FileVersion != Windows() || info.StringFileInfo.ProductVersion != Windows() {
		t.Fatalf("versioninfo strings = %s %s, want %s", info.StringFileInfo.FileVersion, info.StringFileInfo.ProductVersion, Windows())
	}
	for _, name := range []string{"file", "product"} {
		q := info.FixedFileInfo.FileVersion
		if name == "product" {
			q = info.FixedFileInfo.ProductVersion
		}
		if got := q.String(); got != Windows() {
			t.Errorf("versioninfo %s numbers = %s, want %s", name, got, Windows())
		}
	}
}

type quad struct {
	Major, Minor, Patch, Build int
}

func (q quad) String() string {
	return strings.Join([]string{
		strconv.Itoa(q.Major), strconv.Itoa(q.Minor), strconv.Itoa(q.Patch), strconv.Itoa(q.Build),
	}, ".")
}

func read(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}
