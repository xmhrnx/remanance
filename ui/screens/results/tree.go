package results

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/fsys"
	"github.com/xmhrnx/remanance/ui/components"
	"github.com/xmhrnx/remanance/ui/model"
)

// syncTree follows the model: new results replace the tree's roots, and
// a folder opened from the table is selected and revealed in the tree.
func (r *Results) syncTree() {
	if len(r.treeFrom) != len(r.m.Roots) || (len(r.treeFrom) > 0 && r.treeFrom[0] != r.m.Roots[0]) {
		r.treeFrom = r.m.Roots
		r.treeRoots = r.treeRoots[:0]
		for _, n := range r.m.Roots {
			r.treeRoots = append(r.treeRoots, n)
		}
		if len(r.m.Roots) > 0 {
			r.tree.Expand(r.m.Roots[0], true)
		}
		r.shownDir = nil
	}
	if f := r.m.Folder; f != nil && f != r.shownDir {
		r.shownDir = f
		trail := f.Trail()
		for _, a := range trail[:len(trail)-1] {
			r.tree.Expand(a, true)
		}
		r.tree.Select(f)
		r.tree.Reveal(f)
	}
}

func (r *Results) selectFolder(n giode.TreeNode) {
	r.shownDir = n.(*model.Node)
	r.m.OpenFolder(r.shownDir)
}

func (r *Results) goUp() {
	if f := r.m.Folder; f != nil && f.Parent != nil {
		r.m.OpenFolder(f.Parent)
	}
}

func (r *Results) clickRow(e *fsys.Entry, compact bool) func(giode.ClickEvent) {
	return func(ev giode.ClickEvent) {
		if ev.PositionDp.X < components.CheckZone && ev.Source == giode.ClickPointer {
			r.m.Toggle(e)
			return
		}
		if e.IsDir && (ev.Clicks == 2 || compact) {
			giode.AfterLayout(func() { r.m.OpenEntry(e) })
			return
		}
		r.m.Preview = e
		if compact && !e.IsDir {
			r.previewOpen = true
		}
	}
}
