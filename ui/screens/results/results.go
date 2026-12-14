package results

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dropdown"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/giode/v2/ui/components/sheet"
	"github.com/xmhrnx/remanance/engine/scan"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/components"
	"github.com/xmhrnx/remanance/ui/components/preview"
	"github.com/xmhrnx/remanance/ui/model"
)

// Results browses what a scan found and recovers it: the folder tree on
// the left, the open folder's files in the middle, the selected file on
// the right. On a phone the tree and preview step aside: folders open in
// place and a file's preview slides up in a sheet.
type Results struct {
	m *model.Model

	tree      *giode.TreeViewElement
	treeRoots []giode.TreeNode
	treeFrom  []*model.Node
	shownDir  *model.Node

	list     *giode.VirtualListElement
	checkAll *giode.PressableElement
	search   *input.Input
	show     *segmented.Control
	sort     *dropdown.Select
	cats     []*components.FilterChip

	preview     *preview.Preview
	previewOpen bool
	sheet       *sheet.Sheet

	up      *iconbutton.Button
	recover *giode.ButtonElement
	newScan *giode.ButtonElement
	clear   *giode.ButtonElement
	deep    *giode.ButtonElement
	dialog  *RecoverDialog
}

func (r *Results) allChecked() bool {
	rows := r.m.Rows()
	if len(rows) == 0 {
		return false
	}
	for _, e := range rows {
		if !r.m.IsChecked(e) {
			return false
		}
	}
	return true
}

func (r *Results) syncControls(compact bool) (int, int64) {
	r.syncTree()
	files, size := r.m.Selection()
	r.recover.Disabled(files == 0)
	if files > 0 {
		r.recover.Label(locales.T("results.recover_n", "n", files))
	} else {
		r.recover.Label(locales.T("results.recover"))
	}
	if compact {
		// The phone's menu follows the last column clicked on desktop.
		for i, c := range model.SortChoices {
			if c.Order == r.m.Order && r.sort.Selected() != i {
				r.sort.SetSelected(i)
			}
		}
	}
	return files, size
}

func (r *Results) checkRows(giode.ClickEvent) { r.m.CheckAll() }

func (r *Results) deepScan() { r.m.StartScan(scan.Deep) }
