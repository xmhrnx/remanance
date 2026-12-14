package results

import (
	"unicode"
	"unicode/utf8"

	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

func capitalize(s string) string {
	if s == "" {
		return s
	}
	first, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(first)) + s[n:]
}

func (d *RecoverDialog) destinationNote() string {
	if d.m.Source.Kind == disk.KindImage {
		return locales.T("recoverdialog.recovering_from_a_disk_image_only")
	}
	return locales.T("recoverdialog.this_folder_is_on_another_drive")
}

func progressText(p recovery.Progress) string {
	return locales.T("recoverdialog.progress", "done", p.Files, "files", p.TotalFiles,
		"copied", recovery.FormatBytes(p.Done), "size", recovery.FormatBytes(p.Total))
}

func fraction(p recovery.Progress) float32 {
	if p.Total <= 0 {
		return 0
	}
	return float32(float64(p.Done) / float64(p.Total))
}

func reportTitle(rep *recovery.Report) (icon, color, title string) {
	if rep.Recovered == 0 {
		return "alert", "theme.danger", locales.T("recoverdialog.nothing_was_recovered")
	}
	return "check", "theme.success", locales.T("recoverdialog.recovered", "files", shared.Count(rep.Recovered, "file"))
}
