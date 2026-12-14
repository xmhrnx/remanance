package components

import "time"

// FormatTime shows a file time the short way, or a dash when unknown.
func FormatTime(t time.Time) string {
	if t.IsZero() || t.Year() < 1981 {
		return "—"
	}
	if t.Year() == time.Now().Year() {
		return t.Local().Format("Jan 2, 15:04")
	}
	return t.Local().Format("Jan 2, 2006")
}
