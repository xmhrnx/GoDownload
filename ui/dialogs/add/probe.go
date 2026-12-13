package add

import (
	"context"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/ui/components"
	"github.com/godownload/godownload/ui/state"
)

// probe asks the server or the swarm about the entry; done runs on the UI
// goroutine with the result applied.
func (e *addEntry) probe(ctx context.Context, s *state.State, done func()) {
	if e.torrent != nil {
		e.inspect(ctx, s, done)
		return
	}
	go func() {
		p, err := s.M.Probe(ctx, e.in.URL, e.in.Headers)
		if err == nil && p.Torrent {
			// A link to a .torrent file: open the torrent it describes, so
			// its files can be chosen, rather than saving the .torrent.
			data, ferr := s.M.FetchTorrent(ctx, p.URL, e.in.Headers)
			s.App.Post(func() {
				if ctx.Err() != nil {
					return
				}
				if ferr != nil {
					e.probing, e.err = false, ferr
					done()
					return
				}
				e.torrent = &bt.Source{MetaInfo: data}
				e.files = components.NewTorrentFileList(false, nil)
				e.inspect(ctx, s, done)
			})
			return
		}
		s.App.Post(func() {
			if ctx.Err() != nil {
				return
			}
			e.probing, e.probed, e.err = false, p, err
			if err == nil {
				e.in.ApplyFilename(&e.probed)
			}
			done()
		})
	}()
}

// inspect fetches the torrent's file list.
func (e *addEntry) inspect(ctx context.Context, s *state.State, done func()) {
	src := *e.torrent
	go func() {
		meta, err := s.M.InspectTorrent(ctx, src)
		s.App.Post(func() {
			if ctx.Err() != nil {
				return
			}
			e.probing, e.meta, e.err = false, meta, err
			if err == nil {
				e.files.SetFiles(meta.Files)
			}
			done()
		})
	}()
}
