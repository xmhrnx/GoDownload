# GoDownload Setup

The installer is a standalone Giode app. Its GOX pages live in `installer/`. The wizard runs locally, uses the current account and contains the complete desktop app. It does not download an executable during setup.

## Build the installer

Use the Go version in `go.mod` and install the Giode CLI from the matching Giode v2 release. Add the Go bin directory to your PATH.

```sh
go install github.com/xmhrnx/giode/v2/cli/cmd/giode@v2.0.22-alpha.1
go run ./cmd/package
```

Run these commands from the repository root. The second command defaults to the current OS. On Windows, `build.bat` also builds both programs.

| Command | Build host | Setup program |
| --- | --- | --- |
| `go run ./cmd/package linux` | Linux with the Gio development libraries | `dist/linux/godownloadsetup` |
| `go run ./cmd/package windows` | Windows or a Giode Windows cross-build host | `dist/windows/GoDownloadSetup.exe` |
| `go run ./cmd/package macos` | macOS with Xcode command line tools | `dist/macos/GoDownloadSetup.app` |

The packager runs `giode build` twice. It stages a ZIP of the first build in `installer/payload/app.zip`, embeds it in the second build and removes the temporary ZIP. Running the installer project directly without this step lets you preview the pages but cannot install the app. An interrupted build may leave this ZIP behind. Check that no build is running before removing it.

These are development builds. Public distribution still requires appropriate platform signing and, on macOS, notarization. Keep the app and setup versions in the two `giode.toml` files in sync.

## Install or update

Quit GoDownload, including the tray icon. Open the setup program, review the destination and choices, and select **Install**. On **Finish** you can open the app. Existing settings and downloads stay in place.

- **Linux** installs to `~/.local/opt/GoDownload` and creates an entry under the user's XDG applications directory. Install `xdg-utils` for `xdg-mime`. You can choose to make GoDownload the preferred torrent and magnet handler.
- **Windows** installs to `%LOCALAPPDATA%\Programs\GoDownload` and creates a Start menu shortcut. Desktop, sign-in and torrent association options are available. Windows may ask you to confirm default apps or allow torrent connections through the firewall.
- **macOS** installs the bundle to `~/Applications` and registers the app with Launch Services. The Finder **Open With** menu lets you choose GoDownload for torrent files.

Setup registers `godownload://open` so the separately installed browser extension can request a launch. Accept your browser's confirmation prompt when appropriate. No download URL, cookie or token is included in that launch link.

## Remove an installation

Quit the app and turn off start at sign-in first. Switch any default torrent associations to your preferred replacement. Remove the installed executable directory or macOS app bundle listed above.

- On Linux also remove `app.godownload.desktop` from `$XDG_DATA_HOME/applications` (normally `~/.local/share/applications`) and the corresponding default entries from your XDG `mimeapps.list`.
- On Windows remove the GoDownload shortcuts and only the registrations still pointing to the removed executable under `HKCU\Software\Classes`. The keys are `godownload`, and if selected, `magnet`, `GoDownload.Torrent` and the `.torrent` default value.

These steps preserve your GoDownload data and downloaded files.
