package rename

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/toggle"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

// renameRowHeight is the height of a row in the preview.
const renameRowHeight = 44

type token struct{ label, text string }

// tokens are the fields a pattern can hold, offered as chips.
var tokens = []token{
	{locales.T("rename.name"), "{name}"},
	{locales.T("rename.number"), "{n:3}"},
	{locales.T("rename.date_taken"), "{date}"},
	{locales.T("rename.folder"), "{parent}"},
	{locales.T("rename.extension"), "{ext}"},
}

// Rename renames many files at once by rules, showing every new name
// before anything changes.
type Rename struct {
	m       *model.Model
	chooser *shared.FolderChooser
	intro   *scroll.Scroll
	rules   *scroll.Scroll
	list    *giode.VirtualListElement

	pattern   *input.Input
	start     *input.Input
	step      *input.Input
	find      *input.Input
	replace   *input.Input
	ext       *input.Input
	regexp    *toggle.Switch
	matchCase *toggle.Switch
	withExt   *toggle.Switch
	recursive *toggle.Switch
	caseSel   *dropdown.Select
	extSel    *dropdown.Select
	order     *segmented.Control
	chips     []giode.Element

	back  *iconbutton.Button
	again *iconbutton.Button
	apply *giode.ButtonElement
	undo  *giode.ButtonElement
	reset *giode.ButtonElement
}
