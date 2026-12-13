package httpdl

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/godownload/godownload/internal/ratelimit"
)

var crcTable = crc32.MakeTable(crc32.Castagnoli)

// stallTimeout ends a connection that has sent nothing for this long.
const stallTimeout = 30 * time.Second

var bufPool = sync.Pool{New: func() any { b := make([]byte, 32<<10); return &b }}

// fetch downloads seg, marking each block as it completes.
func (d *Downloader) fetch(ctx context.Context, seg *segment) error {
	pos, end := seg.pos.Load(), seg.end.Load()
	if pos >= end {
		return nil
	}
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	req, err := d.request().Build(ctx)
	if err != nil {
		return err
	}
	req.Header.Set("Range", fmt.Sprintf("bytes=%d-%d", pos, end-1))
	resp, err := d.cfg.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// Each connection must refer to the representation we probed. A link
	// can change while a download is running, even between adjacent ranges.
	if resp.StatusCode == http.StatusPartialContent || resp.StatusCode == http.StatusOK {
		if tag := resp.Header.Get("ETag"); tag != "" && d.info.ETag != "" && tag != d.info.ETag {
			return ErrChanged
		}
		if modified := resp.Header.Get("Last-Modified"); modified != "" && d.info.LastModified != "" && modified != d.info.LastModified {
			return ErrChanged
		}
	}
	switch resp.StatusCode {
	case http.StatusPartialContent:
		header := resp.Header.Get("Content-Range")
		total, err := totalFromContentRange(header)
		if err != nil {
			return err
		}
		if total >= 0 && total != d.info.Size {
			return ErrChanged
		}
		start, err := startFromContentRange(header)
		if err != nil {
			return err
		}
		if start != pos {
			return fmt.Errorf("server sent bytes from %d, asked for %d", start, pos)
		}
	case http.StatusOK:
		if resp.ContentLength >= 0 && resp.ContentLength != d.info.Size {
			return ErrChanged
		}
		if pos != 0 {
			return errors.New("the server stopped accepting ranges")
		}
	default:
		return &StatusError{Code: resp.StatusCode}
	}

	stall := time.AfterFunc(stallTimeout, func() { cancel(errors.New("connection stalled")) })
	defer stall.Stop()
	body := ratelimit.Reader(ctx, resp.Body, d.cfg.Limiters...)
	bufp := bufPool.Get().(*[]byte)
	defer bufPool.Put(bufp)
	buf := *bufp

	var crc uint32
	for {
		pos, end = seg.pos.Load(), seg.end.Load()
		if pos >= end {
			return nil
		}
		idx := d.blocks.Index(pos)
		_, blockEnd := d.blocks.Bounds(idx)
		want := min(int64(len(buf)), end-pos, blockEnd-pos)
		n, rerr := body.Read(buf[:want])
		if n > 0 {
			stall.Reset(stallTimeout)
			if err := d.writeAt(buf[:n], pos); err != nil {
				return err
			}
			crc = crc32.Update(crc, crcTable, buf[:n])
			d.received.Add(int64(n))
			pos += int64(n)
			seg.pos.Store(pos)
			if pos == blockEnd {
				d.mu.Lock()
				d.blocks.Mark(idx, crc)
				d.notify()
				d.mu.Unlock()
				crc = 0
			}
		}
		if rerr == io.EOF {
			if pos < seg.end.Load() {
				return io.ErrUnexpectedEOF
			}
			return nil
		}
		if rerr != nil {
			if cause := context.Cause(ctx); cause != nil {
				return cause
			}
			return rerr
		}
	}
}

func (d *Downloader) writeAt(p []byte, off int64) error {
	d.fileMu.RLock()
	defer d.fileMu.RUnlock()
	if d.file == nil {
		return errors.New("file closed")
	}
	_, err := d.file.WriteAt(p, off)
	return err
}
