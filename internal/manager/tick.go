package manager

import (
	"time"

	"github.com/godownload/godownload/internal/bt"
	"github.com/godownload/godownload/internal/model"
)

// loop does the once-a-second housekeeping: speeds, progress, seeding
// limits, schedules, the "when done" action, and saving.
func (m *Manager) loop() {
	defer m.wg.Done()
	t := time.NewTicker(time.Second)
	defer t.Stop()
	lastSave := now()
	lastMinute := -1
	for {
		select {
		case <-m.ctx.Done():
			return
		case at := <-t.C:
			torrents := m.sampleTorrents(at)
			m.mu.Lock()
			anyRunning := m.sampleLocked(at, torrents)
			if minute := at.Hour()*60 + at.Minute(); minute != lastMinute {
				lastMinute = minute
				m.runSchedulesLocked(at)
			}
			ev := m.checkAllDoneLocked()
			if m.dirty && at.Sub(lastSave) > 5*time.Second {
				lastSave = at
				if err := m.saveLocked(); err != nil {
					ev = &Event{Kind: EventInfo, Title: "Couldn't save the download list", Message: err.Error()}
				}
			}
			m.mu.Unlock()
			if ev != nil {
				m.emit(*ev)
			}
			if anyRunning {
				m.changed()
			}
		}
	}
}

// sampleLocked refreshes every running download's stats; it reports whether any runs.
func (m *Manager) sampleLocked(at time.Time, torrents map[*entry]torrentSample) bool {
	any := false
	for _, e := range m.entries {
		if !e.running() {
			continue
		}
		any = true
		switch {
		case e.http != nil:
			m.sampleHTTPLocked(e, at)
		case e.hls != nil:
			m.sampleHLSLocked(e, at)
		case e.torrent != nil:
			if ts, ok := torrents[e]; ok {
				m.sampleTorrentLocked(e, at, ts)
			}
		}
		e.stats.ETA = -1
		if e.stats.DownSpeed > 0 && e.d.Size > 0 {
			e.stats.ETA = (e.d.Size - e.d.Done) / e.stats.DownSpeed
		}
		e.stats.Streaming = e.streams > 0
	}
	return any
}

func (m *Manager) sampleHTTPLocked(e *entry, at time.Time) {
	dl := e.http
	recv := dl.Received()
	e.stats.DownSpeed = e.sample.down.Update(recv, at)
	done, size := dl.Progress()
	if size >= 0 {
		e.d.Size = size
	}
	if e.d.Status != model.StatusVerifying && e.d.Status != model.StatusCompleted {
		e.d.Done = done
	}
	e.stats.Connections = dl.Connections()
	blocks, segs := dl.Snapshot(120)
	e.stats.Blocks = blocks
	e.stats.Segments = e.stats.Segments[:0]
	for _, s := range segs {
		e.stats.Segments = append(e.stats.Segments, model.Segment{Start: s[0], Pos: s[1], End: s[2]})
	}
	if info := dl.Info(); info.URL != "" {
		e.d.Resumable = info.Ranges
	}
	if e.d.Status == model.StatusConnecting && e.stats.Connections > 0 && recv > 0 {
		e.d.Status = model.StatusDownloading
	}
}

func (m *Manager) sampleHLSLocked(e *entry, at time.Time) {
	e.stats.DownSpeed = e.sample.down.Update(e.hls.Received(), at)
	written, total, bytes := e.hls.Progress()
	e.d.Done = bytes
	if written > 0 && total > 0 {
		e.d.Size = bytes * int64(total) / int64(written)
	}
	if total > 0 {
		e.stats.Blocks = []float32{float32(written) / float32(total)}
	}
}

// torrentSample is what the torrent library reports about one torrent.
type torrentSample struct {
	c            bt.Counters
	done, wanted int64
	blocks       []float32
}

// sampleTorrents reads the running torrents' numbers without the manager's
// lock: the library can be busy for seconds (closing a big torrent), and
// holding the lock meanwhile would freeze the list.
func (m *Manager) sampleTorrents(at time.Time) map[*entry]torrentSample {
	m.mu.Lock()
	handles := map[*entry]*bt.Handle{}
	for _, e := range m.entries {
		if e.running() && e.torrent != nil && e.http == nil && e.hls == nil {
			handles[e] = e.torrent
		}
	}
	m.mu.Unlock()
	out := make(map[*entry]torrentSample, len(handles))
	for e, h := range handles {
		s := torrentSample{c: h.Counters(), blocks: h.Coarse(120)}
		s.done, s.wanted = h.Progress()
		h.SamplePeers(at)
		out[e] = s
	}
	return out
}

func (m *Manager) sampleTorrentLocked(e *entry, at time.Time, s torrentSample) {
	c := s.c
	if c.Uploaded < e.sample.uploadSeen {
		// A new session (the torrent was reopened): its counters restarted.
		e.sample.uploadSeen = 0
	}
	e.d.Torrent.Uploaded += c.Uploaded - e.sample.uploadSeen
	e.sample.uploadSeen = c.Uploaded
	e.stats.DownSpeed = e.sample.down.Update(c.Downloaded, at)
	e.stats.UpSpeed = e.sample.up.Update(c.Uploaded, at)
	e.stats.Connections, e.stats.Peers, e.stats.Seeders = c.Peers, c.Peers, c.Seeders
	if s.wanted >= 0 {
		e.d.Done, e.d.Size = s.done, s.wanted
	}
	e.stats.Blocks = s.blocks
	if e.d.Status == model.StatusSeeding && seedLimitReached(e.d) {
		e.logf("Seeding goal reached")
		e.stop()
	}
}

func seedLimitReached(d model.Download) bool {
	t := d.Torrent
	if t.SeedRatio > 0 && d.Size > 0 && float64(t.Uploaded)/float64(d.Size) >= t.SeedRatio {
		return true
	}
	return t.SeedMinutes > 0 && !t.SeedingSince.IsZero() &&
		now().Sub(t.SeedingSince) >= time.Duration(t.SeedMinutes)*time.Minute
}

// checkAllDoneLocked returns the "when done" event the moment the last queued
// or running download finishes.
func (m *Manager) checkAllDoneLocked() *Event {
	work := false
	for _, e := range m.entries {
		if e.busy || (e.running() && e.d.Status.Active()) || (e.d.Status == model.StatusQueued && !e.d.Stopped) {
			work = true
			break
		}
	}
	if work {
		m.hadWork = true
		return nil
	}
	if !m.hadWork {
		return nil
	}
	m.hadWork = false
	action := m.settings.WhenDone
	if action == model.PowerNone {
		return nil
	}
	// One-shot, like "shut down when done" in other download managers.
	m.settings.WhenDone = model.PowerNone
	if err := m.store.SaveSettings(m.settings); err != nil {
		return &Event{Kind: EventInfo, Title: "Couldn't save settings", Message: err.Error()}
	}
	return &Event{Kind: EventAllDone, Title: "All downloads finished", Action: action}
}
