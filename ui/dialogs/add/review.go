package add

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"

	"github.com/godownload/godownload/internal/links"
	"github.com/godownload/godownload/internal/model"
)

// Open shows the dialog with text (links) filled in; with links found it goes
// straight to reviewing them.
func (d *AddDialog) Open(text string) {
	found := links.Find(text)
	if len(found) == 0 {
		d.reset()
		d.text.SetText(text)
		d.open = true
		d.text.Focus()
		return
	}
	in := make([]Incoming, len(found))
	for i, l := range found {
		in[i] = Incoming{URL: l}
	}
	d.Review(in)
}

// Review shows links (from the browser, a paste or a .torrent file) for the
// user to confirm.
func (d *AddDialog) Review(in []Incoming) {
	d.reset()
	d.open = true
	for _, i := range in {
		e := newAddEntry(i)
		d.entries = append(d.entries, e)
		e.probe(d.ctx, d.s, d.probed)
	}
	if len(d.entries) == 1 {
		d.autoName = d.entries[0].name()
		d.name.SetText(d.autoName)
	}
}

// PickTorrent opens a .torrent file from disk.
func (d *AddDialog) PickTorrent() {
	go func() {
		picked, err := files.Pick(context.Background(), d.s.App, files.PickOptions{Types: []string{"torrent", "application/x-bittorrent"}, Multiple: true})
		var in []Incoming
		for _, f := range picked {
			if err != nil {
				err = errors.Join(err, f.Close())
				continue
			}
			data, rerr := ReadTorrent(f)
			if rerr != nil {
				err = rerr
				continue
			}
			in = append(in, Incoming{URL: f.Name, MetaInfo: data})
		}
		d.s.App.Post(func() {
			if errors.Is(err, giode.ErrCanceled) {
				return
			}
			if err != nil {
				d.s.Notify(err)
				return
			}
			if len(in) > 0 {
				d.Review(in)
			}
		})
	}()
}

func (d *AddDialog) reset() {
	if d.stop != nil {
		d.stop()
	}
	d.ctx, d.stop = context.WithCancel(context.Background())
	d.entries = nil
	d.autoName = ""
	d.opts.Reset()
}

func (d *AddDialog) close() {
	d.open = false
	if d.stop != nil {
		d.stop()
	}
}

func (d *AddDialog) continueWithText() {
	if len(links.Find(d.text.Text())) == 0 {
		d.text.Invalid("No links found. Paste a web address, a magnet link or an info hash.")
		return
	}
	d.text.Invalid("")
	d.Open(d.text.Text())
}

// probed runs when an entry's check finishes: once all agree on a category,
// the folder follows it.
func (d *AddDialog) probed() {
	if len(d.entries) == 1 && d.name.Text() == d.autoName {
		d.autoName = d.entries[0].name()
		d.name.SetText(d.autoName)
	}
	var cat model.Category
	for _, e := range d.entries {
		if e.probing {
			return
		}
		c := e.category()
		if cat != "" && c != cat {
			d.opts.SetAuto("")
			return
		}
		cat = c
	}
	d.opts.SetAuto(cat)
}
