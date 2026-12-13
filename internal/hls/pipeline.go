package hls

import (
	"context"
	"os"
	"sync"

	"github.com/godownload/godownload/internal/fileutil"
)

type result struct {
	data []byte
	err  error
}

// fetchAll downloads segments with a few workers and writes them in order.
// Each segment gets a slot; the writer waits on slots in order, so at most
// a window's worth of segments sits in memory.
func (d *Downloader) fetchAll(ctx context.Context, f *os.File, segs []Segment) error {
	ctx, cancel := context.WithCancel(ctx)
	var workers sync.WaitGroup
	defer workers.Wait()
	defer cancel()
	window := d.cfg.Connections * 2
	slots := make([]chan result, len(segs))
	for i := range slots {
		slots[i] = make(chan result, 1)
	}
	sem := make(chan struct{}, window)
	jobs := make(chan int)
	workers.Go(func() {
		defer close(jobs)
		for i := range segs {
			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}
			select {
			case jobs <- i:
			case <-ctx.Done():
				return
			}
		}
	})
	for range d.cfg.Connections {
		workers.Go(func() {
			for i := range jobs {
				data, err := d.fetchSegment(ctx, segs[i])
				slots[i] <- result{data, err}
			}
		})
	}
	for i := range segs {
		var r result
		select {
		case r = <-slots[i]:
		case <-ctx.Done():
			return ctx.Err()
		}
		if r.err != nil {
			return r.err
		}
		if err := d.write(f, r.data, 1); err != nil {
			return err
		}
		<-sem
	}
	return nil
}

// write appends data and records progress; segments counts the segments it holds.
func (d *Downloader) write(f *os.File, data []byte, segments int) error {
	d.mu.Lock()
	off := d.offset
	d.mu.Unlock()
	if _, err := f.WriteAt(data, off); err != nil {
		return err
	}
	d.mu.Lock()
	d.offset += int64(len(data))
	d.written += segments
	st := state{Written: d.written, Offset: d.offset}
	d.mu.Unlock()
	if d.cfg.StatePath != "" && st.Written%10 == 0 {
		if err := f.Sync(); err != nil {
			return err
		}
		return fileutil.WriteJSON(d.cfg.StatePath, st)
	}
	return nil
}
