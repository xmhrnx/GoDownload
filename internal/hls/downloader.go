package hls

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/godownload/godownload/internal/fileutil"
	"github.com/godownload/godownload/internal/httpdl"
	"github.com/godownload/godownload/internal/ratelimit"
)

// Config describes one HLS download.
type Config struct {
	Request     httpdl.Request
	Path        string
	StatePath   string
	Connections int
	Retries     int
	Client      *http.Client
	Limiters    []*ratelimit.Limiter
}

// Downloader fetches every segment of a stream, several at once, and writes
// them in order into one file. It resumes at the first unwritten segment.
type Downloader struct {
	cfg Config

	mu      sync.Mutex
	total   int
	written int
	offset  int64
	keys    map[string][]byte

	received atomic.Int64
}

type state struct {
	Written int   `json:"written"`
	Offset  int64 `json:"offset"`
}

// New prepares a download; nothing happens until Run.
func New(cfg Config) *Downloader {
	if cfg.Connections <= 0 {
		cfg.Connections = 6
	}
	return &Downloader{cfg: cfg, keys: map[string][]byte{}}
}

// Received is the total bytes received, for speed sampling.
func (d *Downloader) Received() int64 { return d.received.Load() }

// Progress is segments written and their total, and the bytes written.
func (d *Downloader) Progress() (written, total int, bytes int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.written, d.total, d.offset
}

// Run downloads until the stream is complete, ctx ends, or a segment fails
// more often than Retries allows.
func (d *Downloader) Run(ctx context.Context) error {
	pl, err := load(ctx, d.cfg.Client, d.cfg.Request)
	if err != nil {
		return err
	}
	if !pl.Ended {
		return ErrLive
	}
	var st state
	if err := fileutil.ReadJSON(d.cfg.StatePath, &st); err != nil {
		st = state{}
	}
	part := d.cfg.Path + fileutil.PartSuffix
	if err := os.MkdirAll(filepath.Dir(part), 0o755); err != nil {
		return fmt.Errorf("creating stream folder: %w", err)
	}
	f, err := os.OpenFile(part, os.O_RDWR|os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	if err := errors.Join(d.download(ctx, f, pl, st), f.Close()); err != nil {
		return fmt.Errorf("saving stream: %w", err)
	}
	if err := os.Rename(part, d.cfg.Path); err != nil {
		return err
	}
	if d.cfg.StatePath != "" {
		// The completed file is already published. A leftover checkpoint
		// is harmless without its matching partial file.
		os.Remove(d.cfg.StatePath)
	}
	return nil
}

func (d *Downloader) download(ctx context.Context, f *os.File, pl *Playlist, st state) error {
	fi, err := f.Stat()
	if err != nil {
		return err
	}
	// The playlist or partial file can change while the download is paused.
	if st.Written < 0 || st.Written > len(pl.Segments) ||
		st.Offset <= 0 || fi.Size() < st.Offset || (st.Written == 0 && pl.Init == "") {
		st = state{}
	}
	if err := f.Truncate(st.Offset); err != nil {
		return err
	}
	d.mu.Lock()
	d.total, d.written, d.offset = len(pl.Segments), st.Written, st.Offset
	clear(d.keys)
	d.mu.Unlock()

	if st.Written == 0 && st.Offset == 0 && pl.Init != "" {
		data, err := d.fetch(ctx, pl.Init)
		if err != nil {
			return err
		}
		if err := d.write(f, data, 0); err != nil {
			return err
		}
	}
	if err := d.fetchAll(ctx, f, pl.Segments[st.Written:]); err != nil {
		return err
	}
	return f.Sync()
}
