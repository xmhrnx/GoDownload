package manager

import (
	"context"
	"errors"
	"io"

	"github.com/godownload/godownload/internal/model"
)

func (m *Manager) torrentMedia(ctx context.Context, e *entry, file int) (Media, error) {
	m.acquireStream(e)
	h, err := m.openTorrent(e)
	m.mu.Lock()
	running := e.running()
	window := int64(max(m.settings.StreamBufferMB, 4)) << 20
	m.mu.Unlock()
	if err != nil {
		m.releaseStream(e)
		return Media{}, err
	}
	if !running {
		h.SetSeed(false) // opened just to read finished data
	}
	if err := h.WaitInfo(ctx); err != nil {
		m.releaseStream(e)
		return Media{}, err
	}
	files := h.Files()
	if file < 0 || file >= len(files) {
		m.releaseStream(e)
		return Media{}, errors.New("no such file in the torrent")
	}
	m.mu.Lock()
	if p := e.d.Torrent.Files; file < len(p) && p[file] == model.PrioritySkip {
		p[file] = model.PriorityNormal
		h.SetPriorities(p)
	}
	m.mu.Unlock()
	m.releaseStream(e)
	return Media{Name: files[file].Path, Size: files[file].Size, Open: func(ctx context.Context) (io.ReadSeekCloser, error) {
		// releaseStream can drop a completed torrent between the metadata
		// lookup above and each Open, including a player's range requests.
		m.acquireStream(e)
		current, err := m.openTorrent(e)
		if err != nil {
			m.releaseStream(e)
			return nil, err
		}
		if err := current.WaitInfo(ctx); err != nil {
			m.releaseStream(e)
			return nil, err
		}
		m.mu.Lock()
		active := e.running()
		m.mu.Unlock()
		if !active {
			current.SetSeed(false)
		}
		current.PrioritizeEnds(file)
		r := current.Reader(ctx, file, window)
		return &releasingReader{ReadSeekCloser: r, release: func() { m.releaseStream(e) }}, nil
	}}, nil
}

type releasingReader struct {
	io.ReadSeekCloser
	release func()
	closed  bool
}

func (r *releasingReader) Close() error {
	if r.closed {
		return nil
	}
	r.closed = true
	err := r.ReadSeekCloser.Close()
	r.release()
	return err
}
