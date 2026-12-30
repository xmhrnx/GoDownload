package manager

import (
	"testing"

	"github.com/godownload/godownload/internal/model"
)

func TestWantsMore(t *testing.T) {
	const skip, normal, high = model.PrioritySkip, model.PriorityNormal, model.PriorityHigh
	for _, c := range []struct {
		name      string
		old, next []model.FilePriority
		want      bool
	}{
		{"raised", []model.FilePriority{normal, skip}, []model.FilePriority{high, skip}, false},
		{"skipped", []model.FilePriority{normal, normal}, []model.FilePriority{normal, skip}, false},
		{"unskipped", []model.FilePriority{normal, skip}, []model.FilePriority{normal, high}, true},
		{"everything was wanted", nil, []model.FilePriority{high, skip}, false},
	} {
		if got := wantsMore(c.old, c.next); got != c.want {
			t.Errorf("%s: %v, want %v", c.name, got, c.want)
		}
	}
}
