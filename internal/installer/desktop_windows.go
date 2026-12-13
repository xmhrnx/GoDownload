package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

func Destination() (string, error) {
	data, err := os.UserCacheDir() // %LocalAppData% on Windows
	if err != nil {
		return "", err
	}
	return filepath.Join(data, "Programs", "GoDownload", "GoDownload.exe"), nil
}

func executable(path string) string       { return path }
func launchCommand(path string) *exec.Cmd { return exec.Command(path) }

func integrate(path string, opts Options) error {
	if err := associate("godownload", path, true); err != nil {
		return err
	}
	if opts.Torrents {
		if err := associate("magnet", path, true); err != nil {
			return err
		}
		if err := associate("GoDownload.Torrent", path, false); err != nil {
			return err
		}
		if err := setClass(".torrent", "GoDownload.Torrent"); err != nil {
			return err
		}
	}
	if opts.Login {
		if err := os.WriteFile(filepath.Join(filepath.Dir(path), "installer-options.json"), []byte(`{"launch-at-login":true}`), 0600); err != nil {
			return err
		}
	}
	if err := shortcut("Programs", path); err != nil {
		return err
	}
	if opts.Desktop {
		return shortcut("Desktop", path)
	}
	return nil
}

func associate(name, path string, protocol bool) error {
	desc := "GoDownload torrent"
	if protocol {
		desc = "URL:GoDownload " + name
	}
	if err := setClass(name, desc); err != nil {
		return err
	}
	if protocol {
		if err := run("reg.exe", "add", classes+name, "/v", "URL Protocol", "/d", "", "/f"); err != nil {
			return err
		}
	}
	return setClass(name+`\shell\open\command`, `"`+path+`" "%1"`)
}

const classes = `HKCU\Software\Classes\`

func setClass(key, value string) error {
	return run("reg.exe", "add", classes+key, "/ve", "/d", value, "/f")
}

func shortcut(folder, path string) error {
	// Resolve redirected special folders with the shell. Do not interpolate
	// user-controlled paths in PowerShell code.
	const script = `$ErrorActionPreference = 'Stop'
$shell = New-Object -ComObject WScript.Shell
$dir = $shell.SpecialFolders.Item($env:GD_LINK_FOLDER)
$link = $shell.CreateShortcut((Join-Path $dir 'GoDownload.lnk'))
$link.TargetPath = $env:GD_LINK_TARGET
$link.Save()`
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	cmd.Env = append(os.Environ(), "GD_LINK_FOLDER="+folder, "GD_LINK_TARGET="+path)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("create %s shortcut: %w %s", folder, err, out)
	}
	return nil
}
