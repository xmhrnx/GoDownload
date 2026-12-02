package components

import (
	"github.com/xmhrnx/giode"

	"github.com/godownload/godownload/ui/theme"
)

// MacTitleBar is the strip along the top of the window on macOS, where the
// app's content runs under a transparent native title bar: the system draws
// the traffic lights, and this holds the title and the drag area in the
// sidebar's color. Elsewhere the window has its own native title bar, styled
// through Config.NativeFrame, and this draws nothing.
type MacTitleBar struct {
	el giode.Element
}

// NewMacTitleBar creates the strip.
func NewMacTitleBar(app *giode.App) *MacTitleBar {
	bar := giode.TitleBar(app, "GoDownload", giode.Styles{
		Background: theme.Sidebar,
		Color:      "theme.text",
		FontSize:   theme.SizeBody,
		FontWeight: giode.FontWeightSemiBold,
	}).Variant(giode.TitleBarMac).NativeButtons()
	return &MacTitleBar{el: giode.OnlyOn(giode.PlatformMacOS, func() giode.Element { return bar })}
}

// Layout draws the strip on macOS only.
func (b *MacTitleBar) Layout(gtx giode.Context) giode.Dimensions { return b.el.Layout(gtx) }
