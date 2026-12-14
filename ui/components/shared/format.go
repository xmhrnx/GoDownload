package shared

import (
	"github.com/godownload/godownload/internal/format"
	"github.com/godownload/godownload/internal/model"
)

func SizeOrUnknown(n int64) string {
	if n <= 0 {
		return "unknown size"
	}
	return format.Bytes(n)
}

func SpeedOrIdle(bps int64) string {
	if bps <= 0 {
		return "0 B/s"
	}
	return format.Speed(bps)
}

func ETAText(it model.Item) string {
	if !it.Status.Active() || it.DownSpeed <= 0 {
		return ""
	}
	return format.ETA(it.ETA)
}
