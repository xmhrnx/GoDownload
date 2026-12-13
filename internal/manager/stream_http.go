package manager

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/godownload/godownload/internal/httpdl"
)

func (m *Manager) httpMedia(ctx context.Context, e *entry) (Media, error) {
	m.acquireStream(e)
	m.mu.Lock()
	dl := m.httpDownloaderLocked(e)
	name := e.d.Name
	m.mu.Unlock()
	size, err := waitSize(ctx, dl)
	if err != nil {
		m.releaseStream(e)
		return Media{}, err
	}
	m.releaseStream(e) // each Open holds its own count
	return Media{Name: name, Size: size, Open: func(ctx context.Context) (io.ReadSeekCloser, error) {
		m.acquireStream(e)
		return &httpStream{ctx: ctx, dl: dl, size: size, release: func() { m.releaseStream(e) }}, nil
	}}, nil
}

func waitSize(ctx context.Context, dl *httpdl.Downloader) (int64, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	for {
		if s := dl.Size(); s >= 0 {
			return s, nil
		}
		select {
		case <-ctx.Done():
			return 0, errors.New("the server didn't say how big the file is, so it can't be streamed")
		case <-time.After(100 * time.Millisecond):
		}
	}
}

// httpStream reads an HTTP download as it arrives.
type httpStream struct {
	ctx     context.Context
	dl      *httpdl.Downloader
	off     int64
	size    int64
	release func()
	closed  bool
}

func (s *httpStream) Read(p []byte) (int, error) {
	if s.off >= s.size {
		return 0, io.EOF
	}
	avail, err := s.dl.WaitAvailable(s.ctx, s.off)
	if err != nil {
		return 0, err
	}
	n, err := s.dl.ReadAt(p[:min(int64(len(p)), avail)], s.off)
	s.off += int64(n)
	if err == io.EOF && n > 0 {
		err = nil
	}
	return n, err
}

func (s *httpStream) Seek(offset int64, whence int) (int64, error) {
	switch whence {
	case io.SeekCurrent:
		offset += s.off
	case io.SeekEnd:
		offset += s.size
	}
	if offset < 0 {
		return 0, errors.New("negative position")
	}
	s.off = offset
	return offset, nil
}

func (s *httpStream) Close() error {
	if !s.closed {
		s.closed = true
		s.release()
	}
	return nil
}
