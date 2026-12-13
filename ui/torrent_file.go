package ui

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/godownload/godownload/ui/dialogs/add"
)

// torrentFile reads a .torrent file given by path.
func torrentFile(path string) (add.Incoming, bool) {
	if !strings.EqualFold(filepath.Ext(path), ".torrent") {
		return add.Incoming{}, false
	}
	f, err := os.Open(path)
	if err != nil {
		return add.Incoming{}, false
	}
	data, err := add.ReadTorrent(f)
	if err != nil {
		return add.Incoming{}, false
	}
	return add.Incoming{URL: filepath.Base(path), MetaInfo: data}, true
}
