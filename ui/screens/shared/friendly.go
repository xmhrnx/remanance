package shared

import (
	"time"

	"github.com/xmhrnx/remanance/locales"
)

// Friendly rounds a duration the way people say it.
func Friendly(d time.Duration) string {
	switch {
	case d <= 0:
		return locales.T("scanning.a_moment")
	case d < time.Minute:
		return locales.T("time.seconds", "s", int(d.Seconds()))
	case d < time.Hour:
		return locales.T("time.minutes", "m", int(d.Minutes()+0.5))
	}
	return locales.T("time.hours", "h", int(d.Hours()), "m", int(d.Minutes())%60)
}
