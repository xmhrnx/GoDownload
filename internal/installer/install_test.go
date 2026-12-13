package installer

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestDeployReplacesAppOnlyAfterValidatingExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "GoDownload")
	bin := executable(target)
	rel, err := filepath.Rel(dir, bin)
	if err != nil {
		t.Fatal(err)
	}
	src := fstest.MapFS{filepath.ToSlash(rel): &fstest.MapFile{Data: []byte("v1")}}
	if err := deploy(src, target); err != nil {
		t.Fatal(err)
	}
	if err := deploy(fstest.MapFS{}, target); err == nil {
		t.Fatal("missing executable was accepted")
	}
	assertContent(t, bin, "v1")
	src[filepath.ToSlash(rel)].Data = []byte("v2")
	if err := deploy(src, target); err != nil {
		t.Fatal(err)
	}
	assertContent(t, bin, "v2")
}

func TestFailedBundleSwapRestoresPreviousVersion(t *testing.T) {
	old := filepath.Join(t.TempDir(), "GoDownload.app")
	bin := bundleExecutable(old)
	if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bin, []byte("v1"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := replaceBundle(filepath.Join(t.TempDir(), "missing"), old); err == nil {
		t.Fatal("missing update was accepted")
	}
	assertContent(t, bin, "v1")
}

func assertContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
