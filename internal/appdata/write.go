package appdata

import (
	"os"
	"path/filepath"
)

// WriteFile replaces path with data without exposing a partial file. It
// creates missing parent directories with mode 0700, writes a private
// temporary file beside path, syncs it to disk, then renames it into place.
// On any failure the previous file is left untouched and the temporary file
// is removed.
func WriteFile(path string, data []byte) error {
	return writeFile(path, data, os.Rename)
}

// WriteNewFile publishes a complete file only if path does not exist.
// Like WriteFile, it syncs a private temporary file before publishing it.
func WriteNewFile(path string, data []byte) error {
	return writeFile(path, data, os.Link)
}

func writeFile(path string, data []byte, publish func(string, string) error) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, "."+filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err = f.Write(data); err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return publish(f.Name(), path)
}
