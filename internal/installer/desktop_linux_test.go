package installer

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

func TestInstallLinux(t *testing.T) {
	dir := t.TempDir()
	home := filepath.Join(dir, "User Name")
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(dir, "config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(dir, "data"))
	t.Setenv("PATH", dir)
	fake := []byte("#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$HOME/handlers\"\n")
	if err := os.WriteFile(filepath.Join(dir, "xdg-mime"), fake, 0755); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	out, err := archive.Create("godownload")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := out.Write([]byte("test payload")); err != nil {
		t.Fatal(err)
	}
	if err := archive.Close(); err != nil {
		t.Fatal(err)
	}
	payload := fstest.MapFS{"payload/app.zip": &fstest.MapFile{Data: buf.Bytes()}}
	if err := Install(payload, Options{}); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(home, ".local", "opt", "GoDownload", "godownload")
	assertContent(t, path, "test payload")
	if info, err := os.Stat(path); err != nil || info.Mode()&0100 == 0 {
		t.Fatal("installed file is not executable")
	}
	assertContent(t, filepath.Join(home, "handlers"), "default app.godownload.desktop x-scheme-handler/godownload\n")
	data, err := os.ReadFile(filepath.Join(dir, "data", "applications", "app.godownload.desktop"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `Exec="`+path+`" %U`) {
		t.Fatalf("unquoted launch path in %s", data)
	}
	if err := Install(payload, Options{Torrents: true}); err != nil {
		t.Fatal(err)
	}
	assertContent(t, filepath.Join(home, "handlers"), "default app.godownload.desktop x-scheme-handler/godownload\ndefault app.godownload.desktop x-scheme-handler/godownload\ndefault app.godownload.desktop x-scheme-handler/magnet\ndefault app.godownload.desktop application/x-bittorrent\n")
}

func TestDesktopEntryEscapesPercentAndDollar(t *testing.T) {
	got := desktopEntry("/home/$guest 100%/godownload", "icon")
	if !strings.Contains(got, `Exec="/home/\\$guest 100%%/godownload" %U`) {
		t.Fatal(got)
	}
}
