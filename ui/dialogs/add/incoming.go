package add

import (
	"github.com/godownload/godownload/internal/categorize"
	"github.com/godownload/godownload/internal/fileutil"
	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
)

// Incoming describes a link from the clipboard, browser or torrent picker.
type Incoming struct {
	URL      string
	Filename string
	Headers  model.RequestHeaders
	MetaInfo []byte
}

// Name prefers a browser-supplied name over an opaque URL path.
func (in Incoming) Name() string {
	if in.Filename != "" {
		return fileutil.Sanitize(in.Filename)
	}
	return fileutil.NameFromURL(in.URL)
}

// ApplyFilename keeps the suggested category in sync with a browser override.
func (in Incoming) ApplyFilename(p *manager.Probed) {
	if in.Filename == "" {
		return
	}
	p.Name = in.Name()
	if c := categorize.ByName(p.Name, ""); c != model.CategoryOther {
		p.Category = c
	}
}
