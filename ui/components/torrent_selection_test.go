package components

import (
	"testing"

	"github.com/godownload/godownload/internal/model"
)

func TestTorrentSelectionRefresh(t *testing.T) {
	l := &TorrentFileList{onChange: func([]model.FilePriority) { t.Fatal("refresh invoked change callback") }}
	for _, priority := range []model.FilePriority{model.PriorityNormal, model.PrioritySkip, model.PriorityHigh} {
		l.SetFiles([]model.TorrentFile{{Path: "movie.mp4", Priority: priority}})
		if got := l.Priorities()[0]; got != priority {
			t.Errorf("got priority %v, want %v", got, priority)
		}
	}
}
