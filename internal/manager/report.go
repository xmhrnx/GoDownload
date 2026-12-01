package manager

import "github.com/godownload/godownload/internal/model"

// Report is one download's state for other apps (see package agentapi).
type Report struct {
	Status model.Status
	Done   int64
	// Size is -1 while unknown.
	Size  int64
	Path  string
	Error string
}

// Report describes download id now. Running web downloads report live byte
// counts rather than the last once-a-second sample.
func (m *Manager) Report(id string) (Report, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	e, err := m.get(id)
	if err != nil {
		return Report{}, err
	}
	r := Report{Status: e.d.Status, Done: e.d.Done, Size: e.d.Size, Path: e.path(), Error: e.d.Error}
	if e.http != nil && e.running() && !e.d.Status.Finished() {
		if done, size := e.http.Progress(); size != 0 {
			r.Done, r.Size = done, size
		}
	}
	return r, nil
}
