package manager

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/godownload/godownload/internal/model"
)

// Media is a file the stream server can serve while it downloads.
type Media struct {
	Name string
	Size int64
	// Open returns a reader whose reads wait for data that hasn't arrived,
	// and make the bytes being read the most urgent download.
	Open func(ctx context.Context) (io.ReadSeekCloser, error)
}

// ErrNotStreamable means the download can't be played until it finishes.
var ErrNotStreamable = errors.New("this download can only be opened once it finishes")

// Media prepares file (a torrent's file index; 0 otherwise) of a download for
// streaming, starting the download if it isn't running.
func (m *Manager) Media(ctx context.Context, id string, file int) (Media, error) {
	m.mu.Lock()
	e, err := m.get(id)
	if err != nil {
		m.mu.Unlock()
		return Media{}, err
	}
	kind, status, path := e.d.Kind, e.d.Status, e.path()
	m.mu.Unlock()

	if kind != model.KindTorrent && status == model.StatusCompleted {
		return fileMedia(path)
	}
	switch kind {
	case model.KindHTTP:
		return m.httpMedia(ctx, e)
	case model.KindTorrent:
		return m.torrentMedia(ctx, e, file)
	}
	return Media{}, ErrNotStreamable
}

func fileMedia(path string) (Media, error) {
	st, err := os.Stat(path)
	if err != nil {
		return Media{}, err
	}
	return Media{Name: st.Name(), Size: st.Size(), Open: func(context.Context) (io.ReadSeekCloser, error) {
		return os.Open(path)
	}}, nil
}

// acquireStream counts a reader on e and makes sure e is downloading.
func (m *Manager) acquireStream(e *entry) {
	m.mu.Lock()
	e.streams++
	e.d.Stopped = false
	if !e.running() && !e.busy {
		if e.d.Status != model.StatusSeeding && e.d.Status != model.StatusCompleted {
			e.d.Status = model.StatusQueued
		}
		if !e.d.Status.Finished() {
			m.startLocked(e)
		}
	}
	m.mu.Unlock()
	m.changed()
}

func (m *Manager) releaseStream(e *entry) {
	m.mu.Lock()
	e.streams--
	if e.streams == 0 && !e.running() && e.torrent != nil {
		e.torrent.Close()
		e.torrent = nil
	}
	m.scheduleLocked()
	m.mu.Unlock()
}

// StreamFiles lists the files a download can stream: a torrent's files (its
// metadata is fetched if needed), or the one file of anything else.
func (m *Manager) StreamFiles(ctx context.Context, id string) ([]model.TorrentFile, error) {
	m.mu.Lock()
	e, err := m.get(id)
	if err != nil {
		m.mu.Unlock()
		return nil, err
	}
	if e.d.Kind != model.KindTorrent {
		f := model.TorrentFile{Path: e.d.Name, Size: e.d.Size, Done: e.d.Done}
		hlsBusy := e.d.Kind == model.KindHLS && e.d.Status != model.StatusCompleted
		m.mu.Unlock()
		if hlsBusy {
			return nil, ErrNotStreamable
		}
		return []model.TorrentFile{f}, nil
	}
	m.mu.Unlock()
	m.acquireStream(e)
	defer m.releaseStream(e)
	h, err := m.openTorrent(e)
	if err != nil {
		return nil, err
	}
	if err := h.WaitInfo(ctx); err != nil {
		return nil, err
	}
	return h.Files(), nil
}
