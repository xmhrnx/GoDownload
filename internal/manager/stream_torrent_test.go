package manager

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/model"
)

// A finished torrent releases its storage between inspecting the media and
// opening the actual stream. Every reader must use live storage.
func TestCompletedTorrentPlayback(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	path := filepath.Join(dir, "clip.mp4")
	const data = "test video"
	if err := os.WriteFile(path, []byte(data), 0o600); err != nil {
		t.Fatal(err)
	}
	info := metainfo.Info{PieceLength: 16 << 10}
	if err := info.BuildFromFilePath(path); err != nil {
		t.Fatal(err)
	}
	payload, err := bencode.Marshal(info)
	if err != nil {
		t.Fatal(err)
	}
	mi := metainfo.MetaInfo{InfoBytes: payload}
	var raw bytes.Buffer
	if err := mi.Write(&raw); err != nil {
		t.Fatal(err)
	}
	m, _ := newManager(t)
	s := m.Settings()
	s.TorrentPort, s.DHT, s.ExtraTrackers, s.PortForward = 0, false, false, false
	if err := m.UpdateSettings(s); err != nil {
		t.Fatal(err)
	}
	id, err := m.Add(AddRequest{Kind: model.KindTorrent, Dir: dir, Torrent: &bt.Source{MetaInfo: raw.Bytes()}})
	if err != nil {
		t.Fatal(err)
	}
	item := waitStatus(t, m, id, model.StatusCompleted)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	media, err := m.Media(ctx, id, 0)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		m.engine.WaitClosed(item.Torrent.InfoHash)
		r, err := media.Open(ctx)
		if err != nil {
			t.Fatal(err)
		}
		got, err := io.ReadAll(r)
		if closeErr := r.Close(); closeErr != nil {
			t.Error(closeErr)
		}
		if err != nil || string(got) != data {
			t.Fatalf("read = %q, %v", got, err)
		}
	}
}
