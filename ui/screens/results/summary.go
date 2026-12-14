package results

import (
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

func (r *Results) facts() string {
	res := r.m.Result
	files, deleted, carved := 0, 0, 0
	if res != nil {
		files, deleted, carved = res.Stats()
	}
	facts := locales.T("results.facts", "files", files, "deleted", deleted, "carved", carved)
	if res != nil && res.Duration > 0 {
		return locales.T("results.facts_scanned", "facts", facts, "time", shared.Friendly(res.Duration))
	}
	return facts
}

func selectionText(files int, size int64) string {
	if files == 0 {
		return locales.T("results.check_the_files_and_folders_to")
	}
	return locales.T("results.selected", "files", shared.Count(files, "file"), "size", recovery.FormatBytes(size))
}
