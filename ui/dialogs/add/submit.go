package add

import (
	"errors"
	"fmt"

	"github.com/xmhrnx/giode/v2"

	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
)

func (d *AddDialog) submit() {
	// A web link still being checked may turn out to be a .torrent; wait for
	// it. Magnet links may be added before their file list arrives (all
	// files are wanted; the Files tab changes that later).
	for _, e := range d.entries {
		if e.probing && e.torrent == nil {
			d.s.Toasts.Show(giode.ToastInfo, "Still checking the link…")
			return
		}
	}
	mode := d.opts.StartMode()
	settings := d.s.M.Settings()
	added, dup := 0, 0
	for _, e := range d.entries {
		cat := d.opts.Category(e.category())
		r := manager.AddRequest{
			Name: e.name(), Category: cat, Dir: d.opts.Dir(cat), Size: e.size(), Start: mode,
		}
		if len(d.entries) == 1 && d.name.Text() != "" {
			r.Name = d.name.Text()
		}
		if e.torrent != nil {
			r.Kind, r.Torrent = model.KindTorrent, e.torrent
			r.Seed, r.SeedRatio = d.opts.seed.Checked(), settings.SeedRatio
			if e.meta.Name != "" {
				r.Files = e.files.Priorities()
			}
		} else {
			r.Kind, r.URL, r.Headers = model.KindHTTP, e.in.URL, e.in.Headers
			if e.err == nil {
				r.Kind, r.URL, r.Resumable = e.probed.Kind, e.probed.URL, e.probed.Resumable
			}
			r.Connections = int(d.opts.conns.Value())
			if len(d.entries) == 1 {
				sum, err := manager.ParseChecksum(d.opts.checksum.Text())
				if err != nil {
					d.opts.checksum.Invalid(err.Error())
					return
				}
				r.Checksum = sum
			}
		}
		_, err := d.s.M.Add(r)
		switch {
		case errors.Is(err, manager.ErrDuplicate):
			dup++
		case err != nil:
			d.s.Notify(err)
		default:
			added++
		}
	}
	d.close()
	if dup > 0 {
		d.s.Toasts.Show(giode.ToastWarning, fmt.Sprintf("%d already in the list", dup))
	}
	if added > 0 && mode == manager.StartScheduled {
		d.s.Toasts.Show(giode.ToastInfo, "Added to the schedule. Set times in the Scheduler.")
	}
}
