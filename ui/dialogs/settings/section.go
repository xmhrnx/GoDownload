package settings

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/godownload/godownload/internal/model"
)

// settingsSection is one page of the settings dialog.
type settingsSection interface {
	Title() string
	Icon() string
	Load(model.Settings)
	Apply(*model.Settings) error
	View() giode.Element
}
