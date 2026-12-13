package manager

import (
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/categorize"
	"github.com/godownload/godownload/internal/fileutil"
	"github.com/godownload/godownload/internal/model"
)

// StartMode says when a new download begins.
type StartMode int

const (
	StartNow StartMode = iota
	StartPaused
	// StartScheduled waits for a schedule's window.
	StartScheduled
)

// AddRequest describes a new download.
type AddRequest struct {
	Kind    model.Kind
	URL     string
	Headers model.RequestHeaders
	Torrent *bt.Source

	Name     string
	Dir      string
	Category model.Category
	Size     int64

	Connections int
	SpeedLimit  int64
	Resumable   bool
	Checksum    string

	Files       []model.FilePriority
	Seed        bool
	UploadLimit int64
	SeedRatio   float64

	Start StartMode

	// Exact saves to Dir/Name as given, replacing a file already there,
	// instead of a sanitized, unused name. Name must be a plain file name.
	Exact bool
	// Urgent starts the download at once, ahead of the queue.
	Urgent bool
}

// ErrDuplicate means the same file or torrent is already in the list.
var ErrDuplicate = errors.New("already in the list")

// Add puts a download in the list and, unless asked otherwise, in the queue.
func (m *Manager) Add(r AddRequest) (string, error) {
	m.mu.Lock()
	defer func() {
		m.mu.Unlock()
		m.changed()
	}()
	d := model.Download{
		ID:             newID(),
		Kind:           r.Kind,
		URL:            r.URL,
		Name:           fileutil.Sanitize(r.Name),
		Dir:            r.Dir,
		Category:       r.Category,
		Size:           r.Size,
		AddedAt:        now(),
		MaxConnections: r.Connections,
		SpeedLimit:     r.SpeedLimit,
		Checksum:       r.Checksum,
		Request:        r.Headers,
		Resumable:      r.Resumable || r.Kind != model.KindHTTP,
		Urgent:         r.Urgent,
		Status:         model.StatusQueued,
	}
	if d.Category == "" {
		d.Category = categorize.ByName(d.Name, "")
	}
	if d.Dir == "" {
		d.Dir = m.dirForLocked(d.Category)
	}
	if r.Kind == model.KindTorrent {
		if r.Torrent == nil {
			return "", errors.New("no torrent given")
		}
		hash, err := bt.HashOf(*r.Torrent)
		if err != nil {
			return "", err
		}
		for _, e := range m.entries {
			if e.d.Torrent != nil && e.d.Torrent.InfoHash == hash {
				return e.d.ID, ErrDuplicate
			}
		}
		if len(r.Torrent.MetaInfo) > 0 {
			// Keep the original metadata and trackers. Adding an already
			// parsed torrent should not open a temporary torrent client.
			path := filepath.Join(m.store.TorrentDir(), "torrents", hash+".torrent")
			if err := fileutil.WriteAtomic(path, r.Torrent.MetaInfo); err != nil {
				return "", fmt.Errorf("saving torrent metadata: %w", err)
			}
		}
		d.Torrent = &model.TorrentOptions{
			InfoHash: hash, Magnet: r.Torrent.Magnet, Seed: r.Seed,
			UploadLimit: r.UploadLimit, SeedRatio: r.SeedRatio, Files: slices.Clone(r.Files),
		}
		if d.Name == "download" {
			d.Name = hash
		}
	} else if r.Exact {
		if err := checkExactName(r.Dir, r.Name); err != nil {
			return "", err
		}
		d.Name = r.Name
	} else {
		d.Name = filepath.Base(fileutil.UniquePath(d.Dir, d.Name, m.reservedLocked))
	}
	switch r.Start {
	case StartPaused:
		d.Status, d.Stopped = model.StatusPaused, true
	case StartScheduled:
		d.Status, d.Stopped, d.Scheduled = model.StatusPaused, true, true
	}
	e := newEntry(d)
	e.logf("Added %s", d.URL)
	m.entries[d.ID] = e
	m.hadWork = m.hadWork || r.Start == StartNow
	m.dirty = true
	m.scheduleLocked()
	return d.ID, nil
}

// reservedLocked reports whether another download will write to path.
func (m *Manager) reservedLocked(path string) bool {
	for _, e := range m.entries {
		if e.d.Kind != model.KindTorrent && e.path() == path {
			return true
		}
	}
	return false
}

// DirFor is the folder a category's downloads go to by default.
func (m *Manager) DirFor(c model.Category) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.dirForLocked(c)
}

func (m *Manager) dirForLocked(c model.Category) string {
	if d := m.settings.CategoryDirs[c]; d != "" {
		return d
	}
	return filepath.Join(m.settings.BaseDir, c.Title())
}

// checkExactName accepts an absolute folder and a plain file name: no
// folders inside the name, so it can't reach outside the folder.
func checkExactName(dir, name string) error {
	if !filepath.IsAbs(dir) {
		return fmt.Errorf("folder %q isn't an absolute path", dir)
	}
	if name == "" || name == "." || name == ".." || filepath.Base(name) != name || strings.ContainsAny(name, `/\`) {
		return fmt.Errorf("file name %q must be a plain name, without folders", name)
	}
	return nil
}
