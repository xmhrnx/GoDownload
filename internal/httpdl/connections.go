package httpdl

import (
	"context"
	"errors"
	"sync"
	"time"
)

func (d *Downloader) runSegmented(ctx context.Context) error {
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)

	stopSaving := d.saveEvery(2 * time.Second)
	d.mu.Lock()
	d.runCtx, d.cancelRun, d.lastErr = ctx, cancel, nil
	d.idle = sync.NewCond(&d.mu)
	d.spawnLocked()
	for d.live > 0 {
		d.idle.Wait()
	}
	d.runCtx, d.cancelRun = nil, nil
	complete, lastErr := d.blocks.Complete(), d.lastErr
	d.mu.Unlock()
	stopSaving()

	if err := context.Cause(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if !complete {
		if lastErr != nil {
			return lastErr
		}
		return errors.New("download stopped before the file was complete")
	}
	return nil
}

// spawnLocked opens connections while there is work and room for them.
// Called with d.mu held.
func (d *Downloader) spawnLocked() {
	// Once the run is stopping (a pause), no connection may start: each one
	// that ends would otherwise start another, and the run never finishes.
	if d.runCtx == nil || d.runCtx.Err() != nil {
		return
	}
	for d.live < d.maxConns && d.hasWork() {
		d.live++
		go d.worker(d.runCtx)
	}
}

// hasWork reports whether a new connection would find something to do.
// Called with d.mu held.
func (d *Downloader) hasWork() bool {
	if d.blocks.Complete() {
		return false
	}
	claimed := d.claimedMask()
	if _, n := d.largestFreeRun(claimed); n > 0 {
		return true
	}
	_, rem := d.largestSegment()
	return rem >= 2*minSplit
}

// saveEvery persists resume data periodically until the returned func is called.
func (d *Downloader) saveEvery(every time.Duration) func() {
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-stop:
				return
			case <-t.C:
				d.saveState()
			}
		}
	}()
	return func() { close(stop); <-done }
}
