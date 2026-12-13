package installer

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func bundleExecutable(path string) string {
	return filepath.Join(path, "Contents", "MacOS", "GoDownload")
}

func replaceBundle(next, path string) error {
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return os.Rename(next, path)
	}
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("unexpected item at %s", path)
	}
	if _, err := os.Stat(bundleExecutable(path)); err != nil {
		return fmt.Errorf("existing folder does not appear to be GoDownload: %w", err)
	}
	backup := path + ".previous"
	if _, err := os.Lstat(backup); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("check previous installation at %s before updating", backup)
	}
	if err := os.Rename(path, backup); err != nil {
		return err
	}
	if err := os.Rename(next, path); err != nil {
		return errors.Join(err, os.Rename(backup, path))
	}
	return os.RemoveAll(backup)
}
