package theme

import "github.com/xmhrnx/giode/v2"

// Frame styles the system's own window frame to match the app: its title bar
// in the sidebar's color, light or dark with the app's theme. Windows 11
// takes every color; older Windows, macOS and X11 Linux the light or dark
// appearance; on macOS the content runs under the title bar (see
// components.MacTitleBar).
var Frame = giode.NativeFrame{
	Appearance:           giode.FrameAppearanceTheme,
	TitleBar:             Sidebar,
	TitleText:            "theme.text",
	Border:               "theme.border",
	Corners:              giode.FrameCornersRound,
	ContentUnderTitleBar: true,
}
