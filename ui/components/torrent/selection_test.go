package torrent

import (
	"testing"

	"github.com/godownload/godownload/internal/model"
)

func TestTorrentSelectionRefresh(t *testing.T) {
	l := &FileList{onChange: func([]model.FilePriority) { t.Fatal("refresh invoked change callback") }}
	for _, priority := range []model.FilePriority{model.PriorityNormal, model.PrioritySkip, model.PriorityHigh} {
		l.SetFiles([]model.TorrentFile{{Path: "movie.mp4", Priority: priority}})
		if got := l.Priorities()[0]; got != priority {
			t.Errorf("got priority %v, want %v", got, priority)
		}
	}
}

func TestPriorityControls(t *testing.T) {
	var got []model.FilePriority
	l := NewFileList(false, func(p []model.FilePriority) { got = p })
	l.SetFiles([]model.TorrentFile{
		{Path: "a.mkv", Size: 1, Priority: model.PriorityNormal},
		{Path: "b.mkv", Size: 2, Priority: model.PriorityNormal},
	})
	want := func(step string, a, b model.FilePriority) {
		t.Helper()
		if len(got) != 2 || got[0] != a || got[1] != b {
			t.Errorf("%s: priorities %v, want [%v %v]", step, got, a, b)
		}
		for i, c := range l.controls {
			if c.check.Checked() != (got[i] != model.PrioritySkip) || levels[c.menu.Selected()].priority != got[i] {
				t.Errorf("%s: file %d's controls don't show %v", step, i, got[i])
			}
		}
	}
	l.controls[0].menu.Choose(0)
	want("high", model.PriorityHigh, model.PriorityNormal)
	l.controls[1].menu.Choose(2)
	want("skip", model.PriorityHigh, model.PrioritySkip)
	if n, size := l.selectedSize(); n != 1 || size != 1 {
		t.Errorf("selected %d files, %d bytes", n, size)
	}
	l.setAll(true)
	want("all", model.PriorityHigh, model.PriorityNormal)
	l.setAll(false)
	want("none", model.PrioritySkip, model.PrioritySkip)
	l.controls[1].menu.Choose(0)
	want("high from skipped", model.PrioritySkip, model.PriorityHigh)
}
