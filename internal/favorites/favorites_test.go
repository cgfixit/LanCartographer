package favorites

import (
	"bytes"
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/local/lancartographer/internal/model"
)

func testHosts() []model.Host {
	return []model.Host{
		{
			IP:       netip.MustParseAddr("192.168.1.10"),
			Alive:    true,
			FoundVia: "ping",
			Name:     "nas",
			MAC:      "00:11:22:33:44:55",
			Vendor:   "Acme",
			Ports: []model.Port{
				{Number: 80, State: model.PortOpen, Service: "http", Title: "NAS UI"},
				{Number: 445, State: model.PortOpen, Service: "smb"},
			},
			Shares: []model.Share{
				{Name: "DATA", Type: model.ShareDisk, Remark: "media", UNC: `\\192.168.1.10\DATA`},
			},
		},
		{
			IP:       netip.MustParseAddr("192.168.1.20"),
			Alive:    false,
			FoundVia: "arp",
			Name:     "printer",
		},
	}
}

func TestLoadMissingFileReturnsNilNil(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	hosts, _, err := Load()
	if err != nil {
		t.Fatalf("Load() on missing file: got error %v, want nil", err)
	}
	if hosts != nil {
		t.Fatalf("Load() on missing file: got %v, want nil", hosts)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	want := testHosts()

	if err := Save(want, false); err != nil {
		t.Fatalf("Save(): %v", err)
	}

	path := filepath.Join(dir, "LanCartographer", "favorites.json")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("expected favorites.json at %s: %v", path, err)
	}

	got, _, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("round trip mismatch:\n got: %+v\nwant: %+v", got, want)
	}
}

func TestSavePreservesExistingFavoritesWithoutValidReplacement(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	path := filepath.Join(dir, "LanCartographer", "favorites.json")
	if err := Save(nil, false); !errors.Is(err, ErrEmpty) {
		t.Fatalf("empty first save returned %v, want ErrEmpty", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("empty first save left a file or failed unexpectedly: %v", err)
	}
	hosts := testHosts()
	if err := Save(hosts, false); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Save(hosts[:1], false); !errors.Is(err, ErrExists) {
		t.Fatalf("unconfirmed replacement returned %v, want ErrExists", err)
	}
	if err := Save(nil, true); !errors.Is(err, ErrEmpty) {
		t.Fatalf("confirmed empty replacement returned %v, want ErrEmpty", err)
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Fatal("rejected saves changed the saved favorites")
	}
}

func TestSaveOverwritesPrevious(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())

	if err := Save(testHosts(), false); err != nil {
		t.Fatalf("Save() first: %v", err)
	}
	second := testHosts()[:1]
	if err := Save(second, true); err != nil {
		t.Fatalf("Save() second: %v", err)
	}
	got, _, err := Load()
	if err != nil {
		t.Fatalf("Load(): %v", err)
	}
	if !reflect.DeepEqual(got, second) {
		t.Fatalf("after overwrite:\n got: %+v\nwant: %+v", got, second)
	}
}

func TestLoadCorruptJSONReturnsError(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)

	sub := filepath.Join(dir, "LanCartographer")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sub, "favorites.json"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, _, err := Load(); err == nil {
		t.Fatal("Load() on corrupt JSON: got nil error, want error")
	}
}

func TestLoadSkipsNonIPv4Favorites(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	want := testHosts()
	rows := []model.Host{
		want[0],
		{IP: netip.MustParseAddr("::1")},
		{IP: netip.MustParseAddr("fe80::1%fixture")},
		{IP: netip.MustParseAddr("::ffff:127.0.0.1")},
		{},
		want[1],
	}
	if err := Save(rows, false); err != nil {
		t.Fatal(err)
	}
	got, skipped, err := Load()
	if err != nil || skipped != 4 || !reflect.DeepEqual(got, want) {
		t.Fatalf("Load = %v, %d, %v", got, skipped, err)
	}
}

func TestConcurrentFirstSavePublishesOneInventory(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	const writers = 16
	start := make(chan struct{})
	results := make(chan error, writers)
	hosts := testHosts()
	for range writers {
		go func() {
			<-start
			results <- Save(hosts, false)
		}()
	}
	close(start)
	saved := 0
	for range writers {
		switch err := <-results; {
		case err == nil:
			saved++
		case !errors.Is(err, ErrExists):
			t.Errorf("unconfirmed save returned %v, want ErrExists", err)
		}
	}
	if saved != 1 {
		t.Errorf("%d unconfirmed saves succeeded, want one", saved)
	}
	got, _, err := Load()
	if err != nil || !reflect.DeepEqual(got, hosts) {
		t.Fatalf("Load = %v, %v; want complete inventory %v", got, err, hosts)
	}
	entries, err := os.ReadDir(filepath.Join(dir, "LanCartographer"))
	if err != nil || len(entries) != 1 {
		t.Fatalf("directory entries = %v, %v; want only favorites.json", entries, err)
	}
}
