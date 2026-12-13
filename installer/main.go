// GoDownload Setup is a standalone Giode application with its own embedded payload.
package main

import (
	"embed"
	"image"
	"log"
	"runtime"

	"github.com/xmhrnx/giode/v2"

	"github.com/godownload/godownload/assets"
	"github.com/godownload/godownload/internal/installer"
	"github.com/godownload/godownload/ui/theme"
)

//go:embed payload
var payload embed.FS

type page int

const (
	welcome page = iota
	options
	finished
)

type wizard struct {
	app                            *giode.App
	step                           page
	busy                           bool
	failure                        error
	destination, platform          string
	logo                           image.Image
	open, torrents, desktop, login *giode.CheckboxElement
	next, back, cancel             *giode.ButtonElement
}

func main() {
	if err := theme.Setup(); err != nil {
		log.Fatal(err)
	}
	giode.SetMode(giode.ModeDark)
	path, err := installer.Destination()
	if err != nil {
		log.Fatal(err)
	}
	w := &wizard{destination: path, logo: assets.Logo(), platform: map[string]string{"darwin": "macOS", "windows": "Windows", "linux": "Linux"}[runtime.GOOS]}
	w.app = giode.New(giode.Config{
		Title: "GoDownload Setup", Icon: assets.Icon, Font: theme.Font,
		Size: image.Pt(824, 492), Center: true, Background: "#101421",
		OnCloseRequest: func() bool { return !w.busy },
	})
	w.controls()
	if err := w.app.Run(w.view); err != nil {
		log.Fatal(err)
	}
}

func (w *wizard) advance() {
	if w.busy {
		return
	}
	switch w.step {
	case welcome:
		w.step = options
	case options:
		opts := installer.Options{Desktop: w.desktop.Checked(), Login: w.login.Checked(), Torrents: w.torrents.Checked()}
		w.busy, w.failure = true, nil
		go func() {
			err := installer.Install(payload, opts)
			w.app.Post(func() {
				w.busy, w.failure = false, err
				if err == nil {
					w.step = finished
				}
			})
		}()
	case finished:
		if w.open.Checked() {
			if err := installer.Launch(); err != nil {
				w.failure = err
				return
			}
		}
		w.app.Quit()
	}
}
