package manager

import (
	"context"
	"slices"
	"time"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/categorize"
	"github.com/godownload/godownload/internal/model"
)

func torrentSource(d model.Download) bt.Source {
	if d.Torrent.Magnet != "" {
		return bt.Source{Magnet: d.Torrent.Magnet}
	}
	return bt.Source{InfoHash: d.Torrent.InfoHash}
}

// openTorrent opens e's torrent in the engine if it isn't open. Opening can
// wait on the torrent library (for a torrent still closing after a pause), so
// it runs without the manager's lock, which the UI needs to stay responsive.
// Called without m.mu held.
func (m *Manager) openTorrent(e *entry) (*bt.Handle, error) {
	m.mu.Lock()
	if e.torrent != nil {
		h := e.torrent
		m.mu.Unlock()
		return h, nil
	}
	eng, err := m.torrentEngine()
	src, dir := torrentSource(e.d), e.d.Dir
	m.mu.Unlock()
	if err != nil {
		return nil, err
	}
	h, err := eng.Open(src, dir)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if e.torrent == nil {
		e.torrent = h
	}
	return e.torrent, nil
}

func (m *Manager) runTorrent(ctx context.Context, e *entry) error {
	h, err := m.openTorrent(e)
	if err != nil {
		return err
	}
	m.mu.Lock()
	verify := e.verify
	e.verify = false
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		if e.streams == 0 {
			h.Close()
			e.torrent = nil
		}
		m.mu.Unlock()
	}()

	m.logf(e.d.ID, "Looking for peers")
	if err := h.WaitInfo(ctx); err != nil {
		return err
	}
	// Read from the library before taking the lock: it can be busy.
	files, name := h.Files(), h.Name()
	m.mu.Lock()
	m.adoptMetaLocked(e, files, name)
	opts := *e.d.Torrent
	opts.Files = slices.Clone(opts.Files)
	m.mu.Unlock()

	if verify {
		if err := m.verifyTorrent(ctx, e, h); err != nil {
			return err
		}
	}
	h.Start(opts.Files, opts.Seed)
	h.SetUploadLimit(opts.UploadLimit)
	m.setStatus(e, model.StatusDownloading)

	for {
		if err := waitComplete(ctx, h); err != nil {
			return err
		}
		_, wanted := h.Progress()
		m.mu.Lock()
		e.d.Size = wanted
		seed := e.d.Torrent.Seed
		if seed {
			if e.d.Torrent.SeedingSince.IsZero() {
				e.d.Torrent.SeedingSince = now()
			}
			m.completeLocked(e, model.StatusSeeding)
		} else {
			m.completeLocked(e, model.StatusCompleted)
		}
		m.mu.Unlock()
		if !seed {
			return nil
		}
		// Seed until paused, the seeding goal is reached (the tick stops it),
		// or more files are selected, which goes back to downloading.
		if err := waitIncomplete(ctx, h); err != nil {
			return nil
		}
		m.logf(e.d.ID, "More files selected; downloading them")
		m.setStatus(e, model.StatusDownloading)
	}
}

// waitIncomplete returns when the torrent wants data it doesn't have, or
// with ctx's error when ctx ends first.
func waitIncomplete(ctx context.Context, h *bt.Handle) error {
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		if done, wanted := h.Progress(); wanted >= 0 && done < wanted {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}

// adoptMetaLocked fills in what the metadata tells: name, size, category, files.
func (m *Manager) adoptMetaLocked(e *entry, files []model.TorrentFile, name string) {
	if e.d.Name == "" || e.d.Name == e.d.Torrent.InfoHash {
		e.d.Name = name
	}
	if len(e.d.Torrent.Files) != len(files) {
		e.d.Torrent.Files = make([]model.FilePriority, len(files))
		for i := range files {
			e.d.Torrent.Files[i] = model.PriorityNormal
		}
	}
	if e.d.Category == "" || e.d.Category == model.CategoryOther {
		names := make([]string, len(files))
		sizes := make([]int64, len(files))
		for i, f := range files {
			names[i], sizes[i] = f.Path, f.Size
		}
		e.d.Category = categorize.Largest(names, sizes)
	}
	m.dirty = true
}

func (m *Manager) verifyTorrent(ctx context.Context, e *entry, h *bt.Handle) error {
	m.setStatus(e, model.StatusVerifying)
	before, _ := h.Progress()
	if err := h.Verify(ctx); err != nil {
		return err
	}
	after, wanted := h.Progress()
	msg := "All data is intact."
	if after < before {
		msg = "Damaged pieces found; downloading them again."
	} else if after < wanted {
		msg = "The data on disk is intact; the rest will download now."
	}
	m.logf(e.d.ID, "Check: %s", msg)
	m.emit(Event{Kind: EventInfo, ID: e.d.ID, Title: e.d.Name, Message: msg})
	return nil
}

func waitComplete(ctx context.Context, h *bt.Handle) error {
	t := time.NewTicker(500 * time.Millisecond)
	defer t.Stop()
	for {
		if done, wanted := h.Progress(); wanted >= 0 && done >= wanted {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-t.C:
		}
	}
}

func (m *Manager) setStatus(e *entry, s model.Status) {
	m.mu.Lock()
	e.d.Status = s
	m.mu.Unlock()
	m.changed()
}
