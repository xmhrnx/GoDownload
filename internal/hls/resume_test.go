package hls

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/godownload/godownload/internal/fileutil"
	"github.com/godownload/godownload/internal/httpdl"
)

func TestInconsistentCheckpoint(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/video.m3u8" {
			w.Write([]byte("#EXTM3U\n#EXTINF:1,\npart.ts\n#EXT-X-ENDLIST\n"))
			return
		}
		w.Write([]byte("video"))
	}))
	defer srv.Close()
	for _, tc := range []struct {
		name string
		st   state
	}{
		{"no bytes", state{Written: 1}},
		{"negative offset", state{Offset: -1}},
		{"negative count", state{Written: -1, Offset: 1}},
		{"shorter playlist", state{Written: 2, Offset: 1}},
		{"shorter file", state{Written: 1, Offset: 6}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			cfg := Config{Path: filepath.Join(dir, "out.ts"), StatePath: filepath.Join(dir, "state.json"),
				Client: srv.Client(), Request: httpdl.Request{URL: srv.URL + "/video.m3u8"}}
			if err := os.WriteFile(cfg.Path+fileutil.PartSuffix, []byte("stale"), 0o600); err != nil {
				t.Fatal(err)
			}
			if err := fileutil.WriteJSON(cfg.StatePath, tc.st); err != nil {
				t.Fatal(err)
			}
			if err := New(cfg).Run(t.Context()); err != nil {
				t.Fatal(err)
			}
			if data, err := os.ReadFile(cfg.Path); err != nil || string(data) != "video" {
				t.Fatalf("output = %q, %v", data, err)
			}
		})
	}
}
