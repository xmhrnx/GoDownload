package main

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
)

// applyInstallerOptions applies what was ticked in the Windows setup program,
// which saves it as installer-options.json next to the executable. It runs
// once: the file is removed after, so later changes in Settings stick.
func applyInstallerOptions(app *giode.App) {
	exe, err := os.Executable()
	if err != nil {
		return
	}
	path := filepath.Join(filepath.Dir(exe), "installer-options.json")
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var opts struct {
		LaunchAtLogin *bool `json:"launch-at-login"`
	}
	if err := json.Unmarshal(data, &opts); err != nil {
		log.Printf("installer options: %v", err)
	} else if opts.LaunchAtLogin != nil && *opts.LaunchAtLogin != app.LaunchAtLogin() {
		if err := app.SetLaunchAtLogin(*opts.LaunchAtLogin); err != nil {
			log.Printf("start at sign-in: %v", err)
			return // try again next start
		}
	}
	if err := os.Remove(path); err != nil {
		log.Printf("installer options: %v", err)
	}
}
