//go:build cgo

package gui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"github.com/local/lancartographer/internal/appdata"
	"github.com/local/lancartographer/internal/favorites"
	"github.com/local/lancartographer/internal/model"
)

func TestSaveFavoritesBlockedWhileScanning(t *testing.T) {
	u := newTestUI(t)
	kept := host("192.168.1.10")
	kept.Name = "kept"
	if err := favorites.Save([]model.Host{kept}, false); err != nil {
		t.Fatal(err)
	}
	path, err := appdata.Path("favorites.json")
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	partial := host("192.168.1.20")
	u.store.set([]model.Host{partial})
	u.scanning = true
	u.onSaveFavorites()

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("Save Favorites overwrote favorites.json while a scan was running")
	}
	top := u.win.Canvas().Overlays().Top()
	if top == nil || !findLabel(top, "Stop the scan before saving favorites.") {
		t.Fatal("Save Favorites during a scan did not show the scan-in-progress message")
	}
	if u.statusErr.Text == "Saved 1 favorite" {
		t.Fatal("Save Favorites reported success while a scan was running")
	}
}

func TestExportBlockedWhileScanning(t *testing.T) {
	u := newTestUI(t)
	path := seedExportFile(t, "OLD EXPORT\n")
	u.store.set([]model.Host{host("192.168.1.10")})
	u.scanning = true
	u.onExport()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "OLD EXPORT\n" {
		t.Fatalf("Export overwrote %s while a scan was running: %q", path, got)
	}
	top := u.win.Canvas().Overlays().Top()
	if top == nil || !findLabel(top, "Stop the scan before exporting the inventory.") {
		t.Fatal("Export during a scan did not show the scan-in-progress message")
	}
	if findButton(top, "Save") {
		t.Fatal("Export opened the save form while a scan was running")
	}
}

func TestExportRefusedWhenInventoryEmpty(t *testing.T) {
	u := newTestUI(t)
	path := seedExportFile(t, "OLD EXPORT\n")
	u.onExport()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "OLD EXPORT\n" {
		t.Fatalf("empty Export overwrote %s: %q", path, got)
	}
	if u.statusErr.Text != "Nothing to export: the inventory is empty" {
		t.Fatalf("empty Export status = %q", u.statusErr.Text)
	}
	if top := u.win.Canvas().Overlays().Top(); top != nil {
		t.Fatal("empty Export opened a dialog")
	}
}

func TestSaveFavoritesReplaceBlockedIfScanStarts(t *testing.T) {
	u := newTestUI(t)
	kept := host("192.168.1.10")
	kept.Name = "kept"
	if err := favorites.Save([]model.Host{kept}, false); err != nil {
		t.Fatal(err)
	}
	path, err := appdata.Path("favorites.json")
	if err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}

	u.store.set([]model.Host{host("192.168.1.20")})
	u.onSaveFavorites()
	top := u.win.Canvas().Overlays().Top()
	yes := buttonNamed(top, "Yes")
	if yes == nil {
		t.Fatal("Save Favorites did not ask to replace the existing file")
	}

	u.scanning = true
	test.Tap(yes)

	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(after) != string(before) {
		t.Fatal("confirming Save Favorites overwrote favorites.json after a scan started")
	}
	top = u.win.Canvas().Overlays().Top()
	if top == nil || !findLabel(top, "Stop the scan before saving favorites.") {
		t.Fatal("replace confirmation during a scan did not show the scan-in-progress message")
	}
}

func TestExportFormBlockedIfScanStarts(t *testing.T) {
	u := newTestUI(t)
	path := seedExportFile(t, "OLD EXPORT\n")
	u.store.set([]model.Host{host("192.168.1.10")})
	u.onExport()
	top := u.win.Canvas().Overlays().Top()
	save := buttonNamed(top, "Save")
	if save == nil {
		t.Fatal("Export did not open the save form")
	}

	u.scanning = true
	test.Tap(save)
	top = u.win.Canvas().Overlays().Top()
	yes := buttonNamed(top, "Yes")
	if yes == nil {
		t.Fatal("Export did not ask to replace the existing file")
	}
	test.Tap(yes)

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "OLD EXPORT\n" {
		t.Fatalf("submitting Export after a scan started overwrote %s: %q", path, got)
	}
}

func TestExportRefusedAfterEmptyScanCompletes(t *testing.T) {
	u := newTestUI(t)
	path := seedExportFile(t, "OLD EXPORT\n")
	u.scanning = true
	u.scanning = false
	u.onExport()

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "OLD EXPORT\n" {
		t.Fatalf("empty Export after a completed scan overwrote %s: %q", path, got)
	}
	if u.statusErr.Text != "Nothing to export: the inventory is empty" {
		t.Fatalf("empty Export status = %q", u.statusErr.Text)
	}
}

func TestExportLoadedFavorites(t *testing.T) {
	u := newTestUI(t)
	h := host("192.168.1.10")
	h.Name = "loaded"
	if err := favorites.Save([]model.Host{h}, false); err != nil {
		t.Fatal(err)
	}
	u.onLoadFavorites()
	if u.store.len() != 1 {
		t.Fatal("Load Favorites did not restore the saved host")
	}

	u.onExport()
	top := u.win.Canvas().Overlays().Top()
	save := buttonNamed(top, "Save")
	if save == nil {
		t.Fatal("Export after Load Favorites did not open the save form")
	}
	test.Tap(save)
	path, err := appdata.Path("inventory.csv")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "192.168.1.10") || !strings.Contains(string(data), "loaded") {
		t.Fatalf("exported favorites = %q", data)
	}
}

func TestSaveFavoritesAndExportAfterScanCompletes(t *testing.T) {
	u := newTestUI(t)
	h := host("192.168.1.10")
	h.Name = "alpha"
	u.store.set([]model.Host{h})
	u.scanning = true
	u.scanning = false

	u.onSaveFavorites()
	if u.statusErr.Text != "Saved 1 favorite" {
		t.Fatalf("Save Favorites after scan status = %q", u.statusErr.Text)
	}
	saved, _, err := favorites.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(saved) != 1 || saved[0].IP != h.IP || saved[0].Name != "alpha" {
		t.Fatalf("saved favorites = %+v", saved)
	}

	u.onExport()
	top := u.win.Canvas().Overlays().Top()
	save := buttonNamed(top, "Save")
	if save == nil {
		t.Fatal("Export after a completed scan did not open the save form")
	}
	test.Tap(save)
	path, err := appdata.Path("inventory.csv")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "192.168.1.10") || !strings.Contains(string(data), "alpha") {
		t.Fatalf("exported inventory = %q", data)
	}
}

func seedExportFile(t *testing.T, contents string) string {
	t.Helper()
	path, err := appdata.Path("inventory.csv")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}
