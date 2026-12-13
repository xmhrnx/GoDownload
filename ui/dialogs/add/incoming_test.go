package add

import (
	"testing"

	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
)

func TestApplyFilename(t *testing.T) {
	for _, tc := range []struct {
		file, want string
		category   model.Category
	}{
		{"App.IPA", "App.IPA", model.CategoryPrograms},
		{"", "archive.zip", model.CategoryArchives},
		{"file:123", "file_123", model.CategoryArchives},
	} {
		t.Run(tc.file, func(t *testing.T) {
			p := manager.Probed{Name: "archive.zip", Category: model.CategoryArchives}
			in := Incoming{Filename: tc.file, URL: "https://example.org/download"}
			in.ApplyFilename(&p)
			if p.Name != tc.want || p.Category != tc.category {
				t.Errorf("got %q in %s, want %q in %s", p.Name, p.Category, tc.want, tc.category)
			}
		})
	}
}
