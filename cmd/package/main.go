// Command package builds GoDownload, then embeds that exact build in Setup.
package main

import (
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

func main() {
	target := runtime.GOOS
	if target == "darwin" {
		target = "macos"
	}
	if len(os.Args) == 2 {
		target = os.Args[1]
	}
	name, ok := map[string]string{"linux": "godownload", "windows": "GoDownload.exe", "macos": "GoDownload.app"}[target]
	if !ok || len(os.Args) > 2 {
		log.Fatal("usage: go run ./cmd/package [linux|windows|macos]")
	}
	if err := build(target, name); err != nil {
		log.Fatal(err)
	}
}

func build(target, name string) (err error) {
	if err := giode(".", target); err != nil {
		return fmt.Errorf("build app: %w", err)
	}
	// Creating exclusively prevents another build from swapping out our payload.
	path := filepath.Join("installer", "payload", "app.zip")
	out, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.Remove(path)) }()
	src := os.DirFS(filepath.Join("dist", target))
	err = pack(out, src, name)
	if err = errors.Join(err, out.Close()); err != nil {
		return fmt.Errorf("pack app: %w", err)
	}
	return giode("installer", target)
}

func giode(dir, target string) error {
	cmd := exec.Command("giode", "build", target)
	cmd.Dir = dir
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}
