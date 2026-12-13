package manager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/godownload/godownload/internal/model"
)

func TestRemoveRejectsNonChildName(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	dir := filepath.Join(root, "downloads")
	if err := os.Mkdir(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	sibling := filepath.Join(root, "keep")
	if err := os.WriteFile(sibling, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := deleteDownloadFiles(model.Download{Dir: dir, Name: filepath.Join("..", "keep")}); err == nil {
		t.Fatal("accepted a path outside the download directory")
	}
	if _, err := os.Stat(sibling); err != nil {
		t.Fatal(err)
	}
}
