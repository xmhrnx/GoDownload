package bt

import (
	"bytes"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/godownload/godownload/internal/fileutil"
)

func (e *Engine) torrentFile(ih metainfo.Hash) string {
	return filepath.Join(e.cfg.DataDir, "torrents", ih.HexString()+".torrent")
}

// saveMetainfo keeps the .torrent once known, so a restart doesn't wait on
// peers for metadata.
func (e *Engine) saveMetainfo(t *torrent.Torrent) {
	select {
	case <-t.GotInfo():
		if err := e.writeMetainfo(t); err != nil {
			log.Printf("saving torrent metadata: %v", err)
		}
	case <-t.Closed():
	}
}

func (e *Engine) writeMetainfo(t *torrent.Torrent) error {
	path := e.torrentFile(t.InfoHash())
	if _, err := os.Stat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	mi := t.Metainfo()
	var data bytes.Buffer
	if err := mi.Write(&data); err != nil {
		return fmt.Errorf("encoding torrent metadata: %w", err)
	}
	return fileutil.WriteAtomic(path, data.Bytes())
}
