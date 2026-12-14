package space

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/space"
	"github.com/xmhrnx/remanance/engine/trash"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/components/charts"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

// maxListed is how many of a folder's items the list beside the map
// shows.
const maxListed = 200

// Space shows what fills a drive or folder: a treemap of it, and its
// largest files and folders in a list beside it.
type Space struct {
	m       *model.Model
	chooser *shared.FolderChooser
	tree    *charts.Treemap
	confirm *shared.Confirm
	intro   *scroll.Scroll
	list    *giode.VirtualListElement
	stop    *giode.ButtonElement
	back    *iconbutton.Button
	up      *iconbutton.Button
	again   *iconbutton.Button
	open    *giode.ButtonElement
	reveal  *giode.ButtonElement
	remove  *giode.ButtonElement
	kinds   kindsOf
}

// kindsOf keeps a folder's totals by kind: summing them walks every
// file below it, too slow to do each frame on a whole drive. Size and
// files tell when something in it was deleted.
type kindsOf struct {
	n     *space.Node
	size  int64
	files int
	kinds []space.KindTotal
}

func (s *Space) askRemove() {
	n := s.m.Space.Selected
	if n == nil || n.Parent == nil {
		return
	}
	what := locales.T("space.the_file")
	if n.IsDir {
		what = locales.T("space.the_folder", "files", shared.Count(n.Files, "file"))
	}
	size := recovery.FormatBytes(n.Size)
	title, msg, yes := locales.T("space.move_to_the_trash"), locales.T("space.trash_message", "name", n.Name, "what", what, "size", size), locales.T("space.move_to_trash")
	if !trash.Supported {
		title, msg, yes = locales.T("space.delete_for_good"), locales.T("space.delete_message", "name", n.Name, "what", what, "size", size), locales.T("space.delete")
	}
	s.confirm.Ask(title, msg, yes, func() { s.m.TrashSpace(n) })
}

func (s *Space) rows() []*space.Node {
	c := s.m.Space.Current
	if c == nil {
		return nil
	}
	if len(c.Children) > maxListed {
		return c.Children[:maxListed]
	}
	return c.Children
}

func (s *Space) rowCount() int { return len(s.rows()) }

func (s *Space) legendKinds(n *space.Node) []space.KindTotal {
	c := &s.kinds
	if c.n != n || c.size != n.Size || c.files != n.Files {
		*c = kindsOf{n: n, size: n.Size, files: n.Files, kinds: n.Kinds()}
	}
	kinds := c.kinds[:min(6, len(c.kinds))]
	for i, k := range kinds {
		if k.Size == 0 {
			return kinds[:i]
		}
	}
	return kinds
}

func nodeKind(n *space.Node) string {
	if n.IsDir {
		return locales.T("space.folder_files", "files", shared.Number(int64(n.Files)))
	}
	return shared.Label(space.KindOf(n.Name).Label())
}
