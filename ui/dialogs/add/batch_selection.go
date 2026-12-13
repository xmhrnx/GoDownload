package add

import (
	"fmt"
	"strings"

	"github.com/xmhrnx/giode/v2"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/categorize"
	"github.com/godownload/godownload/internal/links"
	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
)

func (d *BatchDialog) Open(items []Incoming, title string) {
	d.items, d.title = items, title
	d.checks = make([]*giode.CheckboxElement, len(items))
	for i, it := range items {
		cb := giode.Input.Checkbox("", giode.Styles{Background: "theme.primary"})
		// Pre-select what looks like a file rather than a page.
		cb.SetChecked(links.IsTorrent(it.URL) || categorize.ByName(it.Name(), "") != model.CategoryOther)
		d.checks[i] = cb
	}
	d.filter.SetText("")
	d.open = true
}

func (d *BatchDialog) shown(i int) bool {
	words := strings.Fields(strings.ToLower(d.filter.Text()))
	if len(words) == 0 {
		return true
	}
	u := strings.ToLower(d.items[i].URL)
	for _, w := range words {
		if strings.Contains(u, strings.TrimPrefix(w, ".")) {
			return true
		}
	}
	return false
}

func (d *BatchDialog) setShown(on bool) {
	for i, cb := range d.checks {
		if d.shown(i) {
			cb.SetChecked(on)
		}
	}
}

func (d *BatchDialog) submit() {
	n, failed := 0, 0
	var first error
	for i, cb := range d.checks {
		if !cb.Checked() || !d.shown(i) {
			continue
		}
		it := d.items[i]
		r := manager.AddRequest{Kind: model.KindHTTP, URL: it.URL, Headers: it.Headers, Name: it.Name(), Size: -1}
		if links.IsTorrent(it.URL) {
			src, _ := bt.ParseSource(it.URL)
			r = manager.AddRequest{Kind: model.KindTorrent, Torrent: &src, Seed: d.s.M.Settings().SeedByDefault}
		}
		if _, err := d.s.M.Add(r); err != nil {
			if first == nil {
				first = err
			}
			failed++
		} else {
			cb.SetChecked(false)
			n++
		}
	}
	if first != nil {
		d.s.Notify(fmt.Errorf("added %d downloads, %d failed: %w", n, failed, first))
		return
	}
	d.open = false
	d.s.Toasts.Show(giode.ToastSuccess, fmt.Sprintf("Added %d downloads", n))
}
