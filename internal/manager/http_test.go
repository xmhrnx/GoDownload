package manager

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/godownload/godownload/internal/model"
)

func TestChunkedDownloadSize(t *testing.T) {
	t.Parallel()
	const data = "download"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.(http.Flusher).Flush()
		w.Write([]byte(data))
	}))
	defer srv.Close()
	m, _ := newManager(t)
	id, err := m.Add(AddRequest{Kind: model.KindHTTP, URL: srv.URL, Name: "data", Size: -1})
	if err != nil {
		t.Fatal(err)
	}
	item := waitStatus(t, m, id, model.StatusCompleted)
	if item.Done != int64(len(data)) || item.Size != item.Done {
		t.Errorf("completed size = %d/%d, want %d bytes", item.Done, item.Size, len(data))
	}
}

func TestRepairWithoutChecksumsRestarts(t *testing.T) {
	t.Parallel()
	const data = "download"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(data))
	}))
	defer srv.Close()
	m, events := newManager(t)
	id, err := m.Add(AddRequest{Kind: model.KindHTTP, URL: srv.URL, Name: "data"})
	if err != nil {
		t.Fatal(err)
	}
	waitStatus(t, m, id, model.StatusCompleted)
	path, err := m.Path(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Repair(id); err != nil {
		t.Fatal(err)
	}
	timeout := time.After(5 * time.Second)
	for {
		select {
		case ev := <-events:
			if ev.Kind != EventInfo {
				continue
			}
			waitStatus(t, m, id, model.StatusCompleted)
			if got, err := os.ReadFile(path); err != nil || string(got) != data {
				t.Fatalf("repaired file = %q, %v", got, err)
			}
			return
		case <-timeout:
			t.Fatal("repair never reported a result")
		}
	}
}
