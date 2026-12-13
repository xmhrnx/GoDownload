// Package installer deploys the embedded app to the current user's account.
package installer

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
)

type Options struct {
	Torrents bool
	Desktop  bool
	Login    bool
}

// Install reads only the archive built into the wizard. Never accept a path,
// URL or installation directory from a protocol handler.
func Install(payload fs.FS, opts Options) error {
	path, err := Destination()
	if err != nil {
		return err
	}
	data, err := fs.ReadFile(payload, "payload/app.zip")
	if err != nil {
		return fmt.Errorf("installer missing app, rebuild with go run ./cmd/package: %w", err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("read app archive: %w", err)
	}
	if err := deploy(archive, path); err != nil {
		return fmt.Errorf("install app: %w", err)
	}
	if err := integrate(path, opts); err != nil {
		return fmt.Errorf("app copied, desktop setup failed: %w", err)
	}
	return nil
}

// Keep partial writes on the destination volume and out of the live app.
// Linux and Windows only replace the executable. macOS replaces the bundle.
func deploy(src fs.FS, path string) (err error) {
	parent := filepath.Dir(path)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, ".godownload-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(stage)) }()
	if err := os.CopyFS(stage, src); err != nil {
		return err
	}
	next := filepath.Join(stage, filepath.Base(path))
	bin := executable(next)
	if info, err := os.Stat(bin); err != nil {
		return err
	} else if !info.Mode().IsRegular() || info.Size() == 0 {
		return fmt.Errorf("invalid executable %s", bin)
	}
	if err := os.Chmod(bin, 0755); err != nil {
		return err
	}
	if bin == next {
		return os.Rename(next, path)
	}
	return replaceBundle(next, path)
}

// Launch starts the installed app independently of the wizard.
func Launch() error {
	path, err := Destination()
	if err != nil {
		return err
	}
	cmd := launchCommand(path)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

func run(name string, args ...string) error {
	out, err := exec.Command(name, args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("%s: %w %s", name, err, out)
	}
	return nil
}
