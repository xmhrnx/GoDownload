package httpdl

import (
	"context"
	"errors"
	"net/http"
	"time"
)

// worker is one connection: it claims work, fetches it, and retries with
// backoff until there is nothing left or it has failed too often.
func (d *Downloader) worker(ctx context.Context) {
	err := d.work(ctx)
	d.mu.Lock()
	defer d.mu.Unlock()
	d.live--
	if err != nil {
		d.lastErr = err
		var se *StatusError
		if d.cancelRun != nil && (errors.Is(err, ErrChanged) || errors.As(err, &se) && se.Expired()) {
			d.cancelRun(err)
		}
	}
	if d.live == 0 {
		d.idle.Broadcast()
	}
}

func (d *Downloader) work(ctx context.Context) error {
	fails := 0
	for {
		if ctx.Err() != nil {
			return nil // paused or stopped
		}
		d.mu.Lock()
		seg := d.claim()
		d.mu.Unlock()
		if seg == nil {
			return nil
		}
		err := d.fetch(ctx, seg)
		d.release(seg)
		if err == nil {
			fails = 0
			continue
		}
		if ctx.Err() != nil {
			return nil
		}
		if errors.Is(err, ErrChanged) {
			return err
		}
		var se *StatusError
		if errors.As(err, &se) {
			if se.Expired() {
				return err
			}
			if (se.Code == http.StatusTooManyRequests || se.Code == http.StatusServiceUnavailable) && d.giveUpSeat() {
				// The server limits connections; carry on with fewer.
				return nil
			}
		}
		fails++
		if fails > d.cfg.Retries {
			return err
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(backoff(fails)):
		}
	}
}

func backoff(fails int) time.Duration {
	d := time.Second << min(fails-1, 5)
	return min(d, 30*time.Second)
}

// giveUpSeat lowers the connection limit when others are still working.
func (d *Downloader) giveUpSeat() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.live <= 1 {
		return false
	}
	d.maxConns = max(1, d.live-1)
	return true
}

func (d *Downloader) release(s *segment) {
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.segs, s)
	// The freed range may be work for a connection that isn't open yet.
	d.spawnLocked()
}
