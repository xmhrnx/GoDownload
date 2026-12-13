package ui

import (
	"context"
	"strings"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/links"
	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
	"github.com/godownload/godownload/internal/server"
	"github.com/godownload/godownload/ui/dialogs/add"
)

// FromBrowser takes links the extension sent. Runs on the UI goroutine.
func (r *Root) FromBrowser(in []server.Link, batch bool) {
	r.s.App.ShowWindow()
	items := make([]add.Incoming, len(in))
	for i, l := range in {
		items[i] = add.Incoming{
			URL: l.URL, Filename: l.Filename,
			Headers: model.RequestHeaders{Referrer: l.Referrer, Cookies: l.Cookies, UserAgent: l.UserAgent},
		}
	}
	if batch {
		title := ""
		if len(in) > 0 {
			title = in[0].PageTitle
		}
		r.dialogs.Batch.Open(items, title)
		return
	}
	settings := r.s.M.Settings()
	if len(items) == 1 && in[0].Silent && !settings.AskWhereToSave {
		r.addQuietly(items[0])
		return
	}
	r.dialogs.Add.Review(items)
}

// addQuietly adds a link to its category folder without asking.
func (r *Root) addQuietly(in add.Incoming) {
	s := r.s
	if src, ok := bt.ParseSource(in.URL); ok {
		_, err := s.M.Add(manager.AddRequest{Kind: model.KindTorrent, Torrent: &src, Seed: s.M.Settings().SeedByDefault})
		s.Notify(err)
		return
	}
	go func() {
		p, err := s.M.Probe(context.Background(), in.URL, in.Headers)
		s.App.Post(func() {
			if err != nil || p.Torrent {
				// Let the user see what failed, or pick a torrent's files.
				r.dialogs.Add.Review([]add.Incoming{in})
				return
			}
			in.ApplyFilename(&p)
			_, err := s.M.Add(manager.AddRequest{Kind: p.Kind, URL: p.URL, Headers: in.Headers, Name: p.Name,
				Category: p.Category, Dir: s.M.DirFor(p.Category), Size: p.Size, Resumable: p.Resumable})
			s.Notify(err)
		})
	}()
}

// OpenArgs handles what the app was launched with: links, magnet links and
// .torrent files (from the file manager or a second launch).
func (r *Root) OpenArgs(args []string) {
	var items []add.Incoming
	for _, a := range args {
		// The browser wake-up scheme never carries downloads. They arrive via the API.
		if strings.HasPrefix(strings.ToLower(a), "godownload:") {
			if strings.EqualFold(strings.TrimSuffix(a, "/"), "godownload://open") {
				r.s.App.ShowWindow()
			}
			continue
		}
		if l := links.Find(a); len(l) > 0 {
			items = append(items, add.Incoming{URL: l[0]})
			continue
		}
		if in, ok := torrentFile(a); ok {
			items = append(items, in)
		}
	}
	if len(items) > 0 {
		r.s.App.ShowWindow()
		r.dialogs.Add.Review(items)
	}
}
