package main

import (
	"archive/zip"
	"bytes"
	"io/fs"
	"testing"
	"testing/fstest"
)

func TestPackOnlySelectedBundle(t *testing.T) {
	const bin = "GoDownload.app/Contents/MacOS/GoDownload"
	src := fstest.MapFS{
		bin: &fstest.MapFile{Data: []byte("test"), Mode: 0755},
		"GoDownload.app/Contents/_CodeSignature/CodeResources": &fstest.MapFile{Data: []byte("signature")},
		"unrelated.zip": &fstest.MapFile{},
	}
	var buf bytes.Buffer
	if err := pack(&buf, src, "GoDownload.app"); err != nil {
		t.Fatal(err)
	}
	r, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if err := fstest.TestFS(r, bin, "GoDownload.app/Contents/_CodeSignature/CodeResources"); err != nil {
		t.Fatal(err)
	}
	if info, err := fs.Stat(r, bin); err != nil || info.Mode()&0100 == 0 {
		t.Fatal("missing executable or permissions")
	}
	if len(r.File) != 2 {
		t.Fatalf("archive contains %d files", len(r.File))
	}
}
