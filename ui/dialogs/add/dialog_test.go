package add

import (
	"fmt"
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"
	"github.com/xmhrnx/giode/v2/ui/elements"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
	"github.com/godownload/godownload/internal/store"
	"github.com/godownload/godownload/ui/state"
	"github.com/godownload/godownload/ui/theme"
)

// torrentDialog is the dialog reviewing a torrent with n files.
func torrentDialog(t *testing.T, n int) *Dialog {
	t.Helper()
	m, err := manager.New(store.Open(t.TempDir()), func() {}, func(manager.Event) {})
	if err != nil {
		t.Fatal(err)
	}
	if err := theme.Setup(); err != nil {
		t.Fatal(err)
	}
	theme.Apply(model.ThemeDark)
	d := NewDialog(state.New(nil, m, nil, nil))
	d.opts.Reset()
	e := &addEntry{torrent: &bt.Source{}, meta: bt.Meta{Name: "Season one"}}
	for i := range n {
		e.meta.Files = append(e.meta.Files, model.TorrentFile{
			Path: fmt.Sprintf("Season one/Episode %d.mkv", i+1), Size: 1 << 30, Priority: model.PriorityNormal})
	}
	e.initFiles()
	e.files.SetFiles(e.meta.Files)
	d.entries, d.open = []*addEntry{e}, true
	d.name.SetText("Season one")
	return d
}

// render lays the dialog out in a window and returns what's in it
// and its drawing.
func render(t *testing.T, d *Dialog, size image.Point) ([]elements.SemanticNode, *op.Ops) {
	t.Helper()
	var router input.Router
	var ops op.Ops
	var nodes []elements.SemanticNode
	for range 3 {
		elements.SetWindowSize(size)
		elements.BeginFrame()
		elements.BeginSemantics()
		ops.Reset()
		gtx := layout.Context{Ops: &ops, Source: router.Source(), Now: time.Now(),
			Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(size)}
		d.Layout(gtx)
		elements.DrainPortals(gtx)
		nodes = elements.EndSemantics()
		router.Frame(&ops)
		elements.EndFrame()
	}
	return nodes, &ops
}

func TestButtonsShowBelowLongFileList(t *testing.T) {
	for _, n := range []int{2, 200} {
		for _, size := range []image.Point{{X: 900, Y: 560}, {X: 1100, Y: 720}, {X: 1400, Y: 1000}} {
			nodes, _ := render(t, torrentDialog(t, n), size)
			found := 0
			for _, node := range nodes {
				if node.Kind != elements.SemanticButton || node.Label != "Download" && node.Label != "Cancel" {
					continue
				}
				found++
				if b := node.Bounds; b.Dy() < 30 || !b.In(image.Rectangle{Max: size}) {
					t.Errorf("%d files, %v window: %s button at %v", n, size, node.Label, b)
				}
			}
			if found != 2 {
				t.Errorf("%d files, %v window: %d of 2 buttons", n, size, found)
			}
		}
	}
}
