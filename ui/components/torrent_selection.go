package components

import (
	"github.com/xmhrnx/giode/v2"

	"github.com/godownload/godownload/internal/model"
)

// SetFiles shows files. Checkboxes are kept while the file count is unchanged.
func (l *TorrentFileList) SetFiles(files []model.TorrentFile) {
	if len(files) != len(l.files) {
		l.checks = make([]*giode.CheckboxElement, len(files))
		for i := range files {
			cb := giode.Input.Checkbox("", giode.Styles{Background: "theme.primary"})
			cb.OnChange(func(bool) { l.changed() })
			l.checks[i] = cb
		}
	}
	// Two torrents can have the same number of files with different priorities.
	for i, file := range files {
		if len(files) != len(l.files) || l.files[i].Path != file.Path || l.files[i].Priority != file.Priority {
			l.checks[i].SetChecked(file.Priority != model.PrioritySkip)
		}
	}
	l.files = files
}

// Priorities is each file's priority from its checkbox.
func (l *TorrentFileList) Priorities() []model.FilePriority {
	out := make([]model.FilePriority, len(l.checks))
	for i, cb := range l.checks {
		if cb.Checked() {
			out[i] = model.PriorityNormal
			if i < len(l.files) && l.files[i].Priority == model.PriorityHigh {
				out[i] = model.PriorityHigh
			}
		}
	}
	return out
}

func (l *TorrentFileList) setAll(on bool) {
	for _, cb := range l.checks {
		cb.SetChecked(on)
	}
	l.changed()
}

func (l *TorrentFileList) changed() {
	if l.onChange != nil {
		l.onChange(l.Priorities())
	}
}

func (l *TorrentFileList) selectedSize() (n int, size int64) {
	for i, cb := range l.checks {
		if cb.Checked() {
			n++
			size += l.files[i].Size
		}
	}
	return n, size
}
