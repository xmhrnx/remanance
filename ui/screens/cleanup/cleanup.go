package cleanup

import (
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/remanance/engine/cleanup"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/trash"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

// maxCleanRows is how many of a group's items are listed when it's
// opened; the rest are checked and unchecked with the group.
const maxCleanRows = 50

// cleanKinds say what each kind of file is, and its icon.
var cleanKinds = map[cleanup.Kind]struct{ icon, about string }{
	cleanup.Temp:         {"clock", locales.T("cleanup.about_temp")},
	cleanup.Caches:       {"layers", locales.T("cleanup.about_caches")},
	cleanup.BuildCaches:  {"box", locales.T("cleanup.about_build_caches")},
	cleanup.Logs:         {"document", locales.T("cleanup.about_logs")},
	cleanup.Trash:        {"trash", locales.T("cleanup.about_trash")},
	cleanup.Installers:   {"archive", locales.T("cleanup.about_installers")},
	cleanup.OldDownloads: {"history", locales.T("cleanup.about_old_downloads")},
}

// Cleanup frees space: it finds temporary files, caches, logs, the
// trash and forgotten downloads, and cleans the ones checked.
type Cleanup struct {
	m       *model.Model
	scroll  *scroll.Scroll
	open    map[cleanup.Kind]bool // groups showing their items
	again   *giode.ButtonElement
	stop    *giode.ButtonElement
	clean   *giode.ButtonElement
	confirm *shared.Confirm
}

// askClean says what cleaning the checked items will do, and does it if
// the user agrees.
func (c *Cleanup) askClean() {
	items, size := c.m.CleanChecked()
	if len(items) == 0 {
		return
	}
	var deletes, empties, trashes bool
	for _, it := range items {
		switch {
		case it.Kind == cleanup.Trash:
			empties = true
		case it.Kind.ToTrash():
			trashes = true
		default:
			deletes = true
		}
	}
	var msg []string
	if deletes {
		msg = append(msg, locales.T("cleanup.confirm_delete"))
	}
	if empties {
		msg = append(msg, locales.T("cleanup.confirm_empty"))
	}
	if trashes && trash.Supported {
		msg = append(msg, locales.T("cleanup.confirm_trash"))
	} else if trashes {
		msg = append(msg, locales.T("cleanup.confirm_downloads_deleted"))
	}
	c.confirm.Ask(locales.T("cleanup.confirm_title", "size", recovery.FormatBytes(size)), strings.Join(msg, " "), locales.T("cleanup.clean_up"), c.m.CleanUp)
}

// updateActions synchronizes button state and the size shown alongside it.
func (c *Cleanup) updateActions() string {
	st := &c.m.Clean
	items, size := c.m.CleanChecked()
	c.clean.Disabled(len(items) == 0 || st.Cleaning)
	c.again.Disabled(st.Cleaning)
	formatted := recovery.FormatBytes(size)
	if st.Cleaning {
		c.clean.Label(locales.T("cleanup.cleaning_progress", "done", st.Cleaned[0], "of", st.Cleaned[1]))
	} else {
		c.clean.Label(locales.T("cleanup.clean_size", "size", formatted))
	}
	if len(items) == 0 {
		return locales.T("cleanup.nothing_checked")
	}
	return locales.T("cleanup.checked", "size", formatted)
}

func (c *Cleanup) openTool(tool model.Tool) func(giode.ClickEvent) {
	return func(giode.ClickEvent) { c.m.Tool = tool }
}
