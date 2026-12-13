package installer

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/godownload/godownload/assets"
)

func Destination() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "opt", "GoDownload", "godownload"), nil
}

func executable(path string) string       { return path }
func launchCommand(path string) *exec.Cmd { return exec.Command(path) }

func integrate(path string, opts Options) error {
	data := os.Getenv("XDG_DATA_HOME")
	if !filepath.IsAbs(data) {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		data = filepath.Join(home, ".local", "share")
	}
	apps := filepath.Join(data, "applications")
	if err := os.MkdirAll(apps, 0755); err != nil {
		return err
	}
	cfg, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(cfg, 0755); err != nil {
		return err
	}
	icon := filepath.Join(filepath.Dir(path), "icon.png")
	if err := os.WriteFile(icon, assets.Icon, 0644); err != nil {
		return err
	}
	const id = "app.godownload.desktop"
	if err := os.WriteFile(filepath.Join(apps, id), []byte(desktopEntry(path, icon)), 0644); err != nil {
		return err
	}
	if _, err := exec.LookPath("update-desktop-database"); err == nil {
		if err := run("update-desktop-database", apps); err != nil {
			return err
		}
	}
	handlers := []string{"x-scheme-handler/godownload"}
	if opts.Torrents {
		handlers = append(handlers, "x-scheme-handler/magnet", "application/x-bittorrent")
	}
	for _, handler := range handlers {
		if err := run("xdg-mime", "default", id, handler); err != nil {
			return err
		}
	}
	return nil
}

func desktopEntry(path, icon string) string {
	// The desktop entry reader unescapes backslashes before parsing Exec.
	quote := strings.NewReplacer("\\", "\\\\", "\"", "\\\"", "`", "\\`", "$", "\\$", "%", "%%")
	escape := strings.NewReplacer("\\", "\\\\", "\n", "\\n", "\r", "\\r", "\t", "\\t")
	return fmt.Sprintf(`[Desktop Entry]
Type=Application
Name=GoDownload
Exec="%s" %%U
Icon=%s
Terminal=false
Categories=Network;FileTransfer;
MimeType=x-scheme-handler/godownload;x-scheme-handler/magnet;application/x-bittorrent;
`, escape.Replace(quote.Replace(path)), escape.Replace(icon))
}
