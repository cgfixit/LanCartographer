// Package favorites persists the user's favorite hosts as JSON under
// the per-user LanCartographer configuration directory.
package favorites

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"slices"

	"github.com/local/lancartographer/internal/appdata"
	"github.com/local/lancartographer/internal/model"
)

var (
	ErrEmpty  = errors.New("nothing to save: the inventory is empty")
	ErrExists = errors.New("saved favorites already exist")
)

// path returns the favorites file location for the current user.
func path() (string, error) {
	return appdata.Path("favorites.json")
}

// Load returns IPv4 favorites and the number skipped. A missing file is empty.
func Load() ([]model.Host, int, error) {
	p, err := path()
	if err != nil {
		return nil, 0, err
	}
	f, err := os.Open(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, 0, nil
	}
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	var hosts []model.Host
	if err := json.NewDecoder(f).Decode(&hosts); err != nil && !errors.Is(err, io.EOF) {
		return nil, 0, err
	}
	total := len(hosts)
	hosts = slices.DeleteFunc(hosts, func(h model.Host) bool { return !h.IP.Is4() })
	return hosts, total - len(hosts), nil
}

// Save persists a nonempty inventory through the appdata writer. Callers must
// explicitly allow replacement of an existing favorites file.
func Save(hosts []model.Host, replace bool) error {
	if len(hosts) == 0 {
		return ErrEmpty
	}
	p, err := path()
	if err != nil {
		return err
	}
	info, err := os.Lstat(p)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return err
	case !info.Mode().IsRegular():
		return fmt.Errorf("favorites destination is not a regular file: %s", p)
	case !replace:
		return ErrExists
	}
	var buf bytes.Buffer
	if err := model.WriteJSON(&buf, hosts); err != nil {
		return err
	}
	if replace {
		return appdata.WriteFile(p, buf.Bytes())
	}
	err = appdata.WriteNewFile(p, buf.Bytes())
	if errors.Is(err, fs.ErrExist) {
		return ErrExists
	}
	return err
}
