package downloads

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

	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
	"github.com/godownload/godownload/internal/store"
	"github.com/godownload/godownload/ui/state"
)

// A new download must be on screen even though the list otherwise keeps its
// place when rows are added above.
func TestNewDownloadScrollsIntoView(t *testing.T) {
	m, err := manager.New(store.Open(t.TempDir()), func() {}, func(manager.Event) {})
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	add := func(name string) string {
		t.Helper()
		id, err := m.Add(manager.AddRequest{Kind: model.KindHTTP, URL: "http://127.0.0.1:1/" + name,
			Name: name, Dir: dir, Start: manager.StartPaused})
		if err != nil {
			t.Fatal(err)
		}
		time.Sleep(time.Millisecond) // distinct times added
		return id
	}
	for i := range 40 {
		add(fmt.Sprintf("old-%d.zip", i))
	}

	s := state.New(nil, m, nil, nil)
	l := NewList(s)
	var router input.Router
	var ops op.Ops
	frame := func() {
		elements.BeginFrame()
		ops.Reset()
		gtx := layout.Context{Ops: &ops, Source: router.Source(), Now: time.Now(),
			Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(image.Pt(1000, 500))}
		l.Layout(gtx)
		router.Frame(&ops)
		elements.EndFrame()
	}
	s.Refresh()
	frame()
	if first, _ := l.list.VisibleRange(); first != 0 {
		t.Fatalf("starts at row %d", first)
	}

	for _, scroll := range []float32{0, 900} {
		l.list.ScrollBy(0, scroll)
		frame()
		if first, _ := l.list.VisibleRange(); scroll > 0 && first == 0 {
			t.Fatal("did not scroll down")
		}
		id := add(fmt.Sprintf("new-%v.zip", scroll))
		s.Refresh()
		frame()
		if first, _ := l.list.VisibleRange(); s.Visible[first].ID != id {
			t.Errorf("scrolled by %v: top row is %q, want the new download", scroll, s.Visible[first].Name)
		}
	}

	// Refreshes that add nothing leave the place alone.
	l.list.ScrollBy(0, 900)
	frame()
	was, _ := l.list.VisibleRange()
	s.Refresh()
	frame()
	if first, _ := l.list.VisibleRange(); first != was || was == 0 {
		t.Errorf("a plain refresh moved the list from row %d to %d", was, first)
	}
}
