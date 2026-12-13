package hls

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/godownload/godownload/internal/httpdl"
	"github.com/godownload/godownload/internal/ratelimit"
)

func (d *Downloader) fetchSegment(ctx context.Context, s Segment) ([]byte, error) {
	data, err := d.fetch(ctx, s.URL)
	if err != nil || s.Key == nil {
		return data, err
	}
	key, err := d.key(ctx, s.Key.URL)
	if err != nil {
		return nil, err
	}
	return decrypt(data, key, s.Key, s.Seq)
}

func (d *Downloader) key(ctx context.Context, u string) ([]byte, error) {
	d.mu.Lock()
	k, ok := d.keys[u]
	d.mu.Unlock()
	if ok {
		return k, nil
	}
	k, err := d.fetch(ctx, u)
	if err != nil {
		return nil, fmt.Errorf("fetching key: %w", err)
	}
	if len(k) != 16 {
		return nil, errors.New("the stream's key isn't a 16-byte AES key")
	}
	d.mu.Lock()
	d.keys[u] = k
	d.mu.Unlock()
	return k, nil
}

// fetch gets a whole small resource, retrying with backoff.
func (d *Downloader) fetch(ctx context.Context, u string) ([]byte, error) {
	r := d.cfg.Request
	r.URL = u
	var lastErr error
	for attempt := 0; attempt <= d.cfg.Retries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		body, _, err := get(ctx, d.cfg.Client, r)
		if err == nil {
			var data []byte
			data, err = io.ReadAll(ratelimit.Reader(ctx, body, d.cfg.Limiters...))
			body.Close()
			if err == nil {
				d.received.Add(int64(len(data)))
				return data, nil
			}
		}
		lastErr = err
		var se *httpdl.StatusError
		if ctx.Err() != nil || (errors.As(err, &se) && !se.Retryable()) {
			return nil, err
		}
	}
	return nil, lastErr
}
