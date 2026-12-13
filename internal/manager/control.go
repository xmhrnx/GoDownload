package manager

import (
	"github.com/godownload/godownload/internal/model"
)

// Pause stops downloads; they stay paused until resumed. Pausing a seeding
// torrent stops seeding.
func (m *Manager) Pause(ids ...string) {
	m.mu.Lock()
	for _, id := range ids {
		e, err := m.get(id)
		if err != nil {
			continue
		}
		e.d.Stopped = true
		if e.running() {
			e.stop()
		} else if !e.d.Status.Finished() {
			e.d.Status = model.StatusPaused
		}
	}
	m.dirty = true
	m.mu.Unlock()
	m.changed()
}

// Resume queues downloads again. A finished torrent with seeding on goes
// back to seeding.
func (m *Manager) Resume(ids ...string) {
	m.mu.Lock()
	for _, id := range ids {
		e, err := m.get(id)
		if err != nil || e.running() || e.busy {
			continue
		}
		e.d.Stopped = false
		switch {
		case e.d.Status == model.StatusCompleted && e.d.Kind == model.KindTorrent && e.d.Torrent.Seed:
			e.seedDone = false
			e.d.Status = model.StatusQueued
		case !e.d.Status.Finished():
			e.d.Status = model.StatusQueued
			e.d.Error = ""
		}
	}
	m.dirty = true
	m.scheduleLocked()
	m.mu.Unlock()
	m.changed()
}

// PauseAll pauses every unfinished download.
func (m *Manager) PauseAll() {
	m.Pause(m.ids(func(e *entry) bool { return !e.d.Status.Finished() })...)
}

// ResumeAll resumes every paused or failed download.
func (m *Manager) ResumeAll() {
	m.Resume(m.ids(func(e *entry) bool {
		return e.d.Status == model.StatusPaused || e.d.Status == model.StatusFailed
	})...)
}

func (m *Manager) ids(match func(*entry) bool) []string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var ids []string
	for id, e := range m.entries {
		if match(e) {
			ids = append(ids, id)
		}
	}
	return ids
}
