package httpdl

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/godownload/godownload/internal/fileutil"
)

func TestResumeTruncatedPartial(t *testing.T) {
	t.Parallel()
	s := &testServer{data: randomData(2<<20 + 53), ranges: true}
	d, path := newTest(t, s)
	if err := d.Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	part := path + fileutil.PartSuffix
	if err := os.Rename(path, part); err != nil {
		t.Fatal(err)
	}
	if err := os.Truncate(part, int64(len(s.data)-77)); err != nil {
		t.Fatal(err)
	}
	before := s.bytesSent.Load()
	if err := New(d.cfg).Run(t.Context()); err != nil {
		t.Fatal(err)
	}
	checkFile(t, path, s.data)
	if n := s.bytesSent.Load() - before; n > 128<<10 {
		t.Errorf("refetched %d bytes despite intact prefix", n)
	}
}

func TestRangeFileChanged(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name, etag, contentRange string
	}{
		{"new validator", `"new"`, "bytes 0-3/4"},
		{"new length", `"old"`, "bytes 0-3/5"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Header.Get("Range") == "bytes=0-0" {
					w.Header().Set("ETag", `"old"`)
					w.Header().Set("Content-Range", "bytes 0-0/4")
					w.WriteHeader(http.StatusPartialContent)
					w.Write([]byte("a"))
					return
				}
				w.Header().Set("ETag", tc.etag)
				w.Header().Set("Content-Range", tc.contentRange)
				w.WriteHeader(http.StatusPartialContent)
				w.Write([]byte("abcd"))
			}))
			defer srv.Close()
			path := filepath.Join(t.TempDir(), "out")
			d := New(Config{Path: path, Request: Request{URL: srv.URL}, Client: srv.Client()})
			if err := d.Run(t.Context()); !errors.Is(err, ErrChanged) {
				t.Fatalf("Run = %v, want ErrChanged", err)
			}
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("unexpected output file stat error = %v", err)
			}
		})
	}
}
