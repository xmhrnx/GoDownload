package manager

import (
	"fmt"
	"maps"
	"slices"

	"github.com/godownload/godownload/internal/httpdl"
	"github.com/godownload/godownload/internal/model"
)

// The UI edits settings independently of the scheduler and download workers.
func cloneSettings(s model.Settings) model.Settings {
	s.CategoryDirs = maps.Clone(s.CategoryDirs)
	s.Schedules = slices.Clone(s.Schedules)
	return s
}

// Settings returns an independent copy of the current settings.
func (m *Manager) Settings() model.Settings {
	m.mu.Lock()
	defer m.mu.Unlock()
	return cloneSettings(m.settings)
}

// UpdateSettings saves new settings and applies what can change while running.
// Torrent network settings apply after a restart.
func (m *Manager) UpdateSettings(s model.Settings) error {
	m.mu.Lock()
	err := m.updateSettingsLocked(s)
	m.mu.Unlock()
	if err == nil {
		m.changed()
	}
	return err
}

// Commit preferences before changing active limits or starting queued work.
// Serializing with other settings writes keeps memory and disk in sync.
func (m *Manager) updateSettingsLocked(s model.Settings) error {
	client := m.client
	if s.Proxy != m.settings.Proxy {
		var err error
		client, err = httpdl.NewClient(s.Proxy)
		if err != nil {
			return err
		}
	}
	if err := m.store.SaveSettings(s); err != nil {
		return fmt.Errorf("saving settings: %w", err)
	}
	m.settings = cloneSettings(s)
	m.client = client
	m.down.Set(s.DownloadLimit)
	m.up.Set(s.UploadLimit)
	m.scheduleLocked()
	return nil
}
