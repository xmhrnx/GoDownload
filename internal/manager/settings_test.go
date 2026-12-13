package manager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/godownload/godownload/internal/model"
	"github.com/godownload/godownload/internal/store"
)

func TestSettingsIsolation(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t)
	s := m.Settings()
	s.CategoryDirs = map[model.Category]string{model.CategoryMusic: "music"}
	s.Schedules = []model.Schedule{{ID: "morning"}}
	if err := m.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	saved := m.Settings()
	for _, copy := range []model.Settings{s, saved} {
		copy.CategoryDirs[model.CategoryMusic] = "changed"
		copy.Schedules[0].ID = "changed"
	}
	if m.DirFor(model.CategoryMusic) != "music" || m.Settings().Schedules[0].ID != "morning" {
		t.Fatal("editing a settings copy changed the manager's settings")
	}
}

func TestRejectedSettingsKeepLimits(t *testing.T) {
	t.Parallel()
	m, _ := newManager(t)
	s := m.Settings()
	s.Proxy = "http://%"
	s.DownloadLimit, s.UploadLimit = 1234, 4567
	if err := m.UpdateSettings(s); err == nil {
		t.Fatal("invalid proxy accepted")
	}
	if m.down.Rate() != 0 || m.up.Rate() != 0 {
		t.Fatal("rate limits changed after rejecting settings")
	}
}

func TestSaveFailureKeepsPendingChanges(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	m, err := New(store.Open(dir), nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer m.cancel()
	// A directory in place of each target makes atomic replacement fail.
	for _, name := range []string{"settings.json", "downloads.json"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	s := m.Settings()
	s.MaxActive++
	if err := m.UpdateSettings(s); err == nil || m.Settings().MaxActive == s.MaxActive {
		t.Fatal("unsaved preferences were applied")
	}
	m.dirty = true
	if err := m.saveLocked(); err == nil || !m.dirty {
		t.Fatal("failed save discarded pending download list changes")
	}
}
