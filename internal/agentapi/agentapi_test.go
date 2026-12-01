package agentapi

import (
	"bytes"
	"io"
	"math/rand"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/godownload/godownload/internal/manager"
	"github.com/godownload/godownload/internal/model"
	"github.com/godownload/godownload/internal/store"
)

func newManager(t *testing.T, maxActive int) *manager.Manager {
	t.Helper()
	dir := t.TempDir()
	st := store.Open(filepath.Join(dir, "data"))
	s := model.DefaultSettings(filepath.Join(dir, "Downloads"))
	s.MaxActive = maxActive
	if err := st.SaveSettings(s); err != nil {
		t.Fatal(err)
	}
	m, err := manager.New(st, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.Start()
	t.Cleanup(func() { m.Close() })
	return m
}

func server(t *testing.T, data []byte, slow bool) string {
	done := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if slow {
			// Hold the connection open, as a big download would, until the test ends.
			select {
			case <-r.Context().Done():
			case <-done:
			}
			return
		}
		http.ServeContent(w, r, "f", time.Unix(0, 0), bytes.NewReader(data))
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(done) }) // runs first: cleanups run last-in, first-out
	return srv.URL
}

func TestAddSavesExactlyAndJumpsTheQueue(t *testing.T) {
	m := newManager(t, 1)
	// Fill the one download slot with something that never finishes.
	if _, err := m.Add(manager.AddRequest{Kind: model.KindHTTP, URL: server(t, nil, true) + "/big.iso", Name: "big.iso"}); err != nil {
		t.Fatal(err)
	}

	data := make([]byte, 3<<20)
	rand.New(rand.NewSource(5)).Read(data)
	folder := filepath.Join(t.TempDir(), "new", "folder")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(folder, "tool v2 (linux).tar.gz")
	if err := os.WriteFile(target, []byte("old version"), 0o644); err != nil {
		t.Fatal(err)
	}

	out, err := Add(m, AddInput{URL: server(t, data, false) + "/x", Folder: folder, FileName: "tool v2 (linux).tar.gz"})
	if err != nil {
		t.Fatal(err)
	}
	var last GetOutput
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if last, err = Get(m, GetInput{ID: out.ID}); err != nil {
			t.Fatal(err)
		}
		if last.Status == "completed" || last.Status == "failed" {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if last.Status != "completed" {
		t.Fatalf("download ended %+v (the queue's limit held it back?)", last)
	}
	if last.Path != target || last.BytesDone != int64(len(data)) || last.BytesTotal != int64(len(data)) {
		t.Fatalf("get_download = %+v", last)
	}
	got, _ := os.ReadFile(target)
	if !bytes.Equal(got, data) {
		t.Fatal("the existing file wasn't replaced with the download")
	}
}

func TestAddCreatesFolder(t *testing.T) {
	m := newManager(t, 4)
	folder := filepath.Join(t.TempDir(), "a", "b")
	out, err := Add(m, AddInput{URL: server(t, []byte("hi"), false) + "/x", Folder: folder, FileName: "hi.txt"})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 200; i++ {
		if g, _ := Get(m, GetInput{ID: out.ID}); g.Status == "completed" {
			if b, _ := os.ReadFile(filepath.Join(folder, "hi.txt")); string(b) == "hi" {
				return
			}
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("not saved into the new folder")
}

func TestAddRejectsUnsafeInput(t *testing.T) {
	m := newManager(t, 4)
	abs := t.TempDir()
	bad := []AddInput{
		{URL: "file:///etc/passwd", Folder: abs, FileName: "x"},
		{URL: "https://example.com/x", Folder: "relative/dir", FileName: "x"},
		{URL: "https://example.com/x", Folder: abs, FileName: "../escape"},
		{URL: "https://example.com/x", Folder: abs, FileName: "sub/x"},
		{URL: "https://example.com/x", Folder: abs, FileName: ""},
	}
	for _, in := range bad {
		if _, err := Add(m, in); err == nil {
			t.Errorf("accepted %+v", in)
		}
	}
	if _, err := Get(m, GetInput{ID: "nope"}); err == nil {
		t.Error("unknown id accepted")
	}
}

func TestHandOffToOpenApp(t *testing.T) {
	m := newManager(t, 4)
	t.Setenv("GIODE_MCP", "1")
	t.Setenv("GIODE_MCP_ADDR", "127.0.0.1:0")
	args := HandOffArg([]string{"magnet:?xt=urn:btih:abc"})

	// Find a free port for the request, as GoCode does.
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := ln.Addr().String()
	ln.Close()
	args[len(args)-1] = "--gocode-mcp=" + addr

	s := NewServer(func() *manager.Manager { return m })
	rest, err := s.Take(args)
	if err != nil {
		t.Fatal(err)
	}
	if len(rest) != 1 || rest[0] != "magnet:?xt=urn:btih:abc" {
		t.Fatalf("other arguments = %q", rest)
	}
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list"}`
	resp, err := http.Post("http://"+addr+"/mcp", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(out), "add_download") || !strings.Contains(string(out), "get_download") {
		t.Fatalf("tools/list = %s", out)
	}

	if _, err := s.Take([]string{"--gocode-mcp=203.0.113.5:9000"}); err == nil {
		t.Fatal("served on an address that isn't this computer")
	}
}
