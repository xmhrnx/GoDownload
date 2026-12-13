package components

import (
	"github.com/godownload/godownload/internal/model"
)

func (r *DownloadRow) open() {
	switch {
	case r.it.Status == model.StatusCompleted || r.it.Status == model.StatusSeeding:
		r.s.OpenFile(r.it.ID)
	case r.it.Category == model.CategoryVideo || r.it.Category == model.CategoryMusic:
		r.s.Actions.Play(r.it.ID)
	case !r.it.Status.Active():
		r.s.M.Resume(r.it.ID)
	}
}

func (r *DownloadRow) togglePrimary() {
	switch {
	case r.it.Status == model.StatusSeeding:
		r.s.Notify(r.s.M.SetSeed(r.it.ID, false))
	case r.it.Status.Finished():
		r.s.OpenFile(r.it.ID)
	case r.it.Status.Active() || r.it.Status == model.StatusQueued && !r.it.Stopped:
		r.s.M.Pause(r.it.ID)
	default:
		r.s.M.Resume(r.it.ID)
	}
}

func (r *DownloadRow) primaryIcon() (string, string) {
	switch {
	case r.it.Status == model.StatusSeeding:
		return "stop", "Stop seeding"
	case r.it.Status.Finished():
		return "external", "Open"
	case r.it.Status.Active() || r.it.Status == model.StatusQueued && !r.it.Stopped:
		return "pause", "Pause"
	default:
		return "play", "Resume"
	}
}
