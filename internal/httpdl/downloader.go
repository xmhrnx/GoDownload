// Package httpdl downloads a file over HTTP(S) with several connections at
// once, resumes after interruptions, repairs damaged blocks, and serves the
// parts already on disk to a player while the rest arrives.
package httpdl

import (
	"context"
	"errors"
	"net/http"
	"os"
	"sync"
	"sync/atomic"

	"github.com/godownload/godownload/internal/ratelimit"
)

// Config describes one download.
type Config struct {
	Request Request
	// Path is where the finished file goes. While downloading, data is written
	// to Path + fileutil.PartSuffix.
	Path string
	// StatePath holds the resume data (which blocks are done, with checksums).
	StatePath   string
	Connections int
	Retries     int
	Client      *http.Client
	Limiters    []*ratelimit.Limiter
	// StreamWindow is how far ahead of a player's position to fetch first.
	StreamWindow int64
	// Log receives problems that don't stop the download.
	Log func(format string, args ...any)
}

// Downloader runs one HTTP download. Create it with New, call Run, and cancel
// Run's context to pause.
type Downloader struct {
	cfg Config

	mu       sync.Mutex
	info     Info
	blocks   *BlockMap // nil when the server can't send ranges
	segs     map[*segment]struct{}
	priority int64
	// changed is closed and replaced whenever a block lands, waking streams.
	changed      chan struct{}
	streamWindow int64
	maxConns     int
	live         int
	runCtx       context.Context
	cancelRun    context.CancelCauseFunc
	lastErr      error
	idle         *sync.Cond
	singleDone   int64 // bytes written in single-connection mode

	fileMu sync.RWMutex
	file   *os.File
	final  bool // the file has its final name

	received atomic.Int64
	running  atomic.Bool
}

// ErrChanged means the file on the server is no longer the one partly downloaded.
var ErrChanged = errors.New("the file on the server changed")

// New prepares a download; nothing happens until Run.
func New(cfg Config) *Downloader {
	if cfg.Connections <= 0 {
		cfg.Connections = 8
	}
	if cfg.StreamWindow <= 0 {
		cfg.StreamWindow = 16 << 20
	}
	return &Downloader{
		cfg:          cfg,
		segs:         map[*segment]struct{}{},
		priority:     -1,
		changed:      make(chan struct{}),
		streamWindow: cfg.StreamWindow,
	}
}

// Received is the total bytes received from the network, for speed sampling.
func (d *Downloader) Received() int64 { return d.received.Load() }

// Running reports whether Run is in progress.
func (d *Downloader) Running() bool { return d.running.Load() }

// Info is what the server said about the file, after Run has started.
func (d *Downloader) Info() Info {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.info
}

// SetConnections changes the connection count while running.
func (d *Downloader) SetConnections(n int) {
	d.mu.Lock()
	d.cfg.Connections = max(1, n)
	d.maxConns = d.cfg.Connections
	d.spawnLocked()
	d.mu.Unlock()
}

// SetRequest replaces the URL and headers, for an expired link refreshed from
// the page. It applies to connections opened from now on.
func (d *Downloader) SetRequest(r Request) {
	d.mu.Lock()
	d.cfg.Request = r
	d.mu.Unlock()
}

func (d *Downloader) request() Request {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.cfg.Request
}

// Progress is bytes done and the total (-1 when unknown).
func (d *Downloader) Progress() (done, size int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.blocks == nil {
		return d.singleDone, d.info.Size
	}
	return d.blocks.DoneBytes(), d.blocks.Size
}

// Snapshot returns a coarse block map and the active segments for display.
func (d *Downloader) Snapshot(buckets int) ([]float32, [][3]int64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	var segs [][3]int64
	for s := range d.segs {
		segs = append(segs, [3]int64{s.start, s.pos.Load(), s.end.Load()})
	}
	if d.blocks == nil {
		if d.info.Size > 0 {
			return []float32{float32(d.singleDone) / float32(d.info.Size)}, segs
		}
		return nil, segs
	}
	return d.blocks.Coarse(buckets), segs
}

// Connections is the number of open connections.
func (d *Downloader) Connections() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.live
}

// Run downloads until the file is complete, ctx is cancelled (a pause), or an
// error that retrying can't fix.
func (d *Downloader) Run(ctx context.Context) error {
	if !d.running.CompareAndSwap(false, true) {
		return errors.New("already running")
	}
	defer d.running.Store(false)

	info, err := Probe(ctx, d.cfg.Client, d.request())
	if err != nil {
		return err
	}
	if err := d.prepare(info); err != nil {
		return err
	}
	if d.blocks == nil {
		err = d.runSingle(ctx)
	} else {
		err = d.runSegmented(ctx)
	}
	if err != nil {
		d.saveState()
		return errors.Join(err, d.Close())
	}
	return d.finish()
}

// notify wakes everything waiting for new data. Called with d.mu held.
func (d *Downloader) notify() {
	close(d.changed)
	d.changed = make(chan struct{})
}
