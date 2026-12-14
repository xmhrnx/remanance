package dupes

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
	"github.com/xmhrnx/remanance/engine/dupes"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/trash"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/components/preview"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

// dupeRowHeight is the height of a row in the results: a group's header
// or one of its files.
const dupeRowHeight = 64

// thresholds are how alike photos must be, by the strictness chosen.
var thresholds = []int{3, 6, 10}

// strictNotes say what each strictness finds.
var strictNotes = []string{
	locales.T("dupes.only_the_same_picture_resized_or"),
	locales.T("dupes.also_lightly_edited_copies_and_burst"),
	locales.T("dupes.also_photos_of_the_same_scene"),
}

// Dupes finds files that are the same and photos and videos that look
// the same, and moves the extra copies to the trash.
type Dupes struct {
	m       *model.Model
	chooser *shared.FolderChooser
	intro   *scroll.Scroll
	similar *toggle.Switch
	strict  *segmented.Control
	start   *giode.ButtonElement
	stop    *giode.ButtonElement
	back    *iconbutton.Button
	show    *segmented.Control
	list    *giode.VirtualListElement
	remove  *giode.ButtonElement
	confirm *shared.Confirm
	thumbs  *preview.Thumbs

	// rows flattens the groups shown: a header, then its files.
	rows    []dupeRow
	rowsFor []dupes.Group
	rowsOf  int
}

type dupeRow struct {
	group int // into the model's groups
	file  int // -1 for the group's header
}

func (d *Dupes) askRemove() {
	n, size := d.m.DupesChecked()
	if n == 0 {
		return
	}
	title := locales.T("dupes.trash_title", "files", shared.Count(n, "file"))
	msg := locales.T("dupes.trash_message", "size", recovery.FormatBytes(size))
	yes := locales.T("dupes.move_to_trash")
	if !trash.Supported {
		title = locales.T("dupes.delete_title", "files", shared.Count(n, "file"))
		msg = locales.T("dupes.delete_message", "size", recovery.FormatBytes(size))
		yes = locales.T("dupes.delete")
	}
	d.confirm.Ask(title, msg, yes, d.m.RemoveDupes)
}
