package bt

import (
	"context"
	"testing"
	"time"
)

func TestWaitInfoReturnsOnDrop(t *testing.T) {
	t.Parallel()
	e := newEngine(t)
	h, err := e.Open(Source{InfoHash: "1234567890123456789012345678901234567890"}, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h.SetPriorities(nil)
	h.CloseWait()
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := h.WaitInfo(ctx); err == nil || ctx.Err() != nil {
		t.Fatalf("metadata wait = %v, expected an immediate closed torrent error", err)
	}
}
