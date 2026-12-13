package schedule

import (
	"fmt"
	"strconv"
	"time"

	"github.com/xmhrnx/giode/v2"

	"github.com/godownload/godownload/internal/model"
)

func (d *SchedulerDialog) Open() {
	d.list = append([]model.Schedule(nil), d.s.M.Settings().Schedules...)
	d.current = -1
	if len(d.list) == 0 {
		d.add()
	} else {
		d.selectSchedule(0)
	}
	d.open = true
}

func (d *SchedulerDialog) add() {
	if !d.commit() {
		return
	}
	s := model.Schedule{
		ID: strconv.FormatInt(time.Now().UnixNano(), 36), Name: fmt.Sprintf("Schedule %d", len(d.list)+1),
		Enabled: true, Start: 2 * 60, Stop: 7 * 60,
	}
	for i := range s.Days {
		s.Days[i] = true
	}
	d.list = append(d.list, s)
	d.current = -1
	d.selectSchedule(len(d.list) - 1)
}

func (d *SchedulerDialog) remove() {
	if d.current < 0 {
		return
	}
	d.list = append(d.list[:d.current], d.list[d.current+1:]...)
	d.current = -1
	if len(d.list) > 0 {
		d.selectSchedule(0)
	}
}

// commit keeps the editor's changes to the current schedule.
func (d *SchedulerDialog) commit() bool {
	if d.current < 0 || d.current >= len(d.list) {
		return true
	}
	s, ok := d.editor.Read()
	if ok {
		d.list[d.current] = s
	}
	return ok
}

func (d *SchedulerDialog) selectSchedule(i int) {
	if !d.commit() {
		return
	}
	d.current = i
	d.editor.Load(d.list[i])
}

func (d *SchedulerDialog) apply() {
	if !d.commit() {
		return
	}
	st := d.s.M.Settings()
	st.Schedules = d.list
	if err := d.s.M.UpdateSettings(st); err != nil {
		d.s.Notify(err)
		return
	}
	d.open = false
	d.s.Toasts.Show(giode.ToastSuccess, "Schedules saved")
}

func (d *SchedulerDialog) index(id string) int {
	for i, s := range d.list {
		if s.ID == id {
			return i
		}
	}
	return -1
}
