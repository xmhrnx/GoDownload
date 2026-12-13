package manager

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/httpdl"
	"github.com/godownload/godownload/internal/model"
)

// maxTorrentFile is the largest .torrent file fetched; real ones are far smaller.
const maxTorrentFile = 32 << 20

// FetchTorrent downloads a .torrent file from a link, with the browser's
// headers (sites often need its cookies), and checks it's a valid torrent.
func (m *Manager) FetchTorrent(ctx context.Context, rawURL string, h model.RequestHeaders) ([]byte, error) {
	m.mu.Lock()
	client := m.client
	m.mu.Unlock()
	req, err := httpdl.Request{URL: rawURL, Headers: h}.Build(ctx)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &httpdl.StatusError{Code: resp.StatusCode}
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxTorrentFile+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxTorrentFile {
		return nil, errors.New("the .torrent file is too large")
	}
	if _, err := bt.HashOf(bt.Source{MetaInfo: data}); err != nil {
		return nil, err
	}
	return data, nil
}

// InspectTorrent fetches a torrent's file list for the add dialog.
func (m *Manager) InspectTorrent(ctx context.Context, src bt.Source) (bt.Meta, error) {
	m.mu.Lock()
	eng, err := m.torrentEngine()
	m.mu.Unlock()
	if err != nil {
		return bt.Meta{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	meta, err := eng.Inspect(ctx, src)
	if errors.Is(err, context.DeadlineExceeded) {
		return meta, fmt.Errorf("no peers sent the torrent's details in time; it may have no seeders")
	}
	return meta, err
}
