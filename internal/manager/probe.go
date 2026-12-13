package manager

import (
	"context"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/godownload/godownload/internal/categorize"
	"github.com/godownload/godownload/internal/fileutil"
	"github.com/godownload/godownload/internal/hls"
	"github.com/godownload/godownload/internal/httpdl"
	"github.com/godownload/godownload/internal/model"
)

// Probed is what the add dialog shows about a link before it's added.
type Probed struct {
	Kind      model.Kind
	URL       string
	Name      string
	Size      int64
	Resumable bool
	Category  model.Category
	Dir       string
	Duplicate string // ID of an unfinished download of the same URL
	// Torrent is set when the link is a .torrent file: it should be opened
	// as a torrent (with its files to choose from), not saved as a file.
	Torrent bool
}

// Probe asks the server about a link.
func (m *Manager) Probe(ctx context.Context, rawURL string, h model.RequestHeaders) (Probed, error) {
	m.mu.Lock()
	client := m.client
	var dup string
	for _, e := range m.entries {
		if e.d.URL == rawURL && !e.d.Status.Finished() {
			dup = e.d.ID
		}
	}
	m.mu.Unlock()

	req := httpdl.Request{URL: rawURL, Headers: h}
	if looksLikeHLS(rawURL) {
		return m.probeHLS(ctx, client, req, dup)
	}
	info, err := httpdl.Probe(ctx, client, req)
	if err != nil {
		return Probed{}, err
	}
	if strings.Contains(strings.ToLower(info.ContentType), "mpegurl") {
		req.URL = info.URL
		return m.probeHLS(ctx, client, req, dup)
	}
	cat := categorize.ByName(info.Name, info.ContentType)
	isTorrent := strings.Contains(strings.ToLower(info.ContentType), "bittorrent") ||
		strings.EqualFold(filepath.Ext(info.Name), ".torrent")
	return Probed{Kind: model.KindHTTP, URL: info.URL, Name: info.Name, Size: info.Size,
		Resumable: info.Ranges, Category: cat, Dir: m.DirFor(cat), Duplicate: dup, Torrent: isTorrent}, nil
}

func (m *Manager) probeHLS(ctx context.Context, client *http.Client, req httpdl.Request, dup string) (Probed, error) {
	ext, err := hls.Extension(ctx, client, req)
	if err != nil {
		return Probed{}, err
	}
	base := fileutil.NameFromURL(req.URL)
	name := strings.TrimSuffix(base, filepath.Ext(base)) + ext
	return Probed{Kind: model.KindHLS, URL: req.URL, Name: name, Size: -1, Resumable: true,
		Category: model.CategoryVideo, Dir: m.DirFor(model.CategoryVideo), Duplicate: dup}, nil
}

func looksLikeHLS(raw string) bool {
	u, err := url.Parse(raw)
	return err == nil && strings.HasSuffix(strings.ToLower(u.Path), ".m3u8")
}
