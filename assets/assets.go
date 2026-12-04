// Package assets embeds the app icon.
package assets

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
)

var (
	// Icon is the app icon at 256 px, the largest Windows takes for a window
	// or tray icon (it drops bigger ones).
	//go:embed icon-256.png
	Icon []byte
	// Tray is the monochrome tray icon (a template icon on macOS).
	//go:embed tray.png
	Tray []byte
	// TrayColor is the full-colour icon at tray size, for Windows and Linux.
	// The Windows tray takes icons of at most 256 px.
	//go:embed tray-color.png
	TrayColor []byte
)

// Logo decodes the icon for drawing in the window.
func Logo() image.Image {
	img, err := png.Decode(bytes.NewReader(Icon))
	if err != nil {
		panic("embedded logo is not a PNG: " + err.Error())
	}
	return img
}
