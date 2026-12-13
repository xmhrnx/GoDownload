package httpdl

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/godownload/godownload/internal/fileutil"
)

// prepare loads resume data, checks the server's file is the same one, and
// opens the file on disk.
func (d *Downloader) prepare(info Info) error {
	var blocks *BlockMap
	if info.Ranges && info.Size >= 0 {
		if saved := d.loadState(); saved != nil && saved.matches(info) {
			blocks = saved.blocks
		} else {
			blocks = NewBlockMap(info.Size)
		}
	}

	if err := os.MkdirAll(filepath.Dir(d.cfg.Path), 0o755); err != nil {
		return err
	}
	path := d.cfg.Path + fileutil.PartSuffix
	final := false
	if _, err := os.Stat(path); os.IsNotExist(err) {
		if _, err := os.Stat(d.cfg.Path); err == nil && blocks != nil && blocks.Count() > 0 {
			// A finished file being repaired: work on it in place.
			path, final = d.cfg.Path, true
		}
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if blocks != nil {
		st, err := f.Stat()
		if err != nil {
			return errors.Join(fmt.Errorf("checking partial file: %w", err), f.Close())
		}
		// A checkpoint can outlive a deleted or shortened file. Clear the
		// incomplete block and everything after it before extending with zeros.
		if st.Size() < info.Size {
			for i := blocks.Index(st.Size()); i < blocks.Len(); i++ {
				blocks.Clear(i)
			}
		}
		if st.Size() != info.Size {
			if err := f.Truncate(info.Size); err != nil {
				return errors.Join(fmt.Errorf("reserving space: %w", err), f.Close())
			}
		}
	}
	d.fileMu.Lock()
	d.file, d.final = f, final
	d.fileMu.Unlock()
	d.mu.Lock()
	d.info, d.blocks, d.singleDone = info, blocks, 0
	d.maxConns = d.cfg.Connections
	d.notify()
	d.mu.Unlock()
	return nil
}

// finish flushes the file, gives it its final name and records the result.
func (d *Downloader) finish() error {
	if err := d.closeAndRename(); err != nil {
		return err
	}
	d.saveState()
	return nil
}

func (d *Downloader) closeAndRename() error {
	d.fileMu.Lock()
	defer d.fileMu.Unlock()
	if d.file == nil {
		return nil
	}
	f := d.file
	d.file = nil
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return fmt.Errorf("flushing finished file: %w", err)
	}
	if !d.final {
		if err := os.Rename(d.cfg.Path+fileutil.PartSuffix, d.cfg.Path); err != nil {
			return fmt.Errorf("renaming finished file: %w", err)
		}
		d.final = true
	}
	return nil
}

// Close releases the file. Call it when the download is removed or paused.
func (d *Downloader) Close() error {
	d.fileMu.Lock()
	defer d.fileMu.Unlock()
	if d.file == nil {
		return nil
	}
	err := d.file.Close()
	d.file = nil
	return err
}
