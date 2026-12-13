package installer

import (
	"os"
	"os/exec"
	"path/filepath"
)

func Destination() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "Applications", "GoDownload.app"), nil
}

func executable(path string) string       { return bundleExecutable(path) }
func launchCommand(path string) *exec.Cmd { return exec.Command("/usr/bin/open", path) }

func integrate(path string, _ Options) error {
	// The bundle's Info.plist declares godownload:, magnet: and .torrent.
	return run("/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister", "-f", path)
}
