package downloads

import (
	"github.com/godownload/godownload/internal/model"
)

// open opens the finished file, streams media, or resumes the transfer.
func (r *Row) open() {
	switch {
	case r.it.Status == model.StatusCompleted || r.it.Status == model.StatusSeeding:
		r.s.OpenFile(r.it.ID)
	case r.it.Category == model.CategoryVideo || r.it.Category == model.CategoryMusic:
		r.s.Actions.Play(r.it.ID)
	case !r.it.Status.Active():
		r.s.M.Resume(r.it.ID)
	}
}

func (r *Row) togglePrimary() {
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

func (r *Row) primaryIcon() (string, string) {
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
