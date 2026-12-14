package charts

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/space"
)

// maxTiles is the most tiles drawn for one folder; smaller entries
// are too small to point at and are omitted.
const maxTiles = 160

// Treemap draws a folder as a squarified treemap: a tile for each file
// and folder in it, sized by the space it takes, each folder's own
// contents drawn inside its tile a shade apart. A click selects a
// tile; a double click, or a click on a selected folder, opens it.
type Treemap struct {
	open, sel func(*space.Node)
}

// NewTreemap returns a treemap that calls open to show a folder and
// selected when a tile is picked.
func NewTreemap(open, selected func(*space.Node)) *Treemap {
	return &Treemap{open: open, sel: selected}
}

func (t *Treemap) draw(cur, selected *space.Node) giode.RawFunc {
	return func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		if cur == nil || size.X <= 0 || size.Y <= 0 {
			return layout.Dimensions{Size: size}
		}
		kids := cur.Children[:min(len(cur.Children), maxTiles)]
		gap := gtx.Dp(2)
		tiles := space.Layout(kids, space.Rect{W: float64(size.X), H: float64(size.Y)})
		for i, tl := range tiles {
			r := image.Rect(int(tl.X), int(tl.Y), int(tl.X+tl.W), int(tl.Y+tl.H))
			r.Max = r.Max.Sub(image.Pt(gap, gap))
			if r.Dx() < 2 || r.Dy() < 2 {
				continue
			}
			n := tl.Node
			tile := giode.Keyed(t, n, func() *mapTile {
				tile := &mapTile{tree: t, node: n}
				tile.button = tile.pressable()
				return tile
			})
			tile.index, tile.selected = i, n == selected
			tile.button.Label(n.Name + ", " + recovery.FormatBytes(n.Size))
			st := op.Offset(r.Min).Push(gtx.Ops)
			g := gtx
			g.Constraints = layout.Exact(r.Size())
			tile.button.Layout(g)
			st.Pop()
		}
		return layout.Dimensions{Size: size}
	}
}

// A tile keeps its button across frames even when the folder is resorted.
type mapTile struct {
	tree     *Treemap
	node     *space.Node
	button   *giode.PressableElement
	index    int
	selected bool
}

func (t *mapTile) click(e giode.ClickEvent) {
	if t.node.IsDir && (e.Clicks == 2 || t.selected) {
		t.tree.open(t.node)
		return
	}
	t.tree.sel(t.node)
}
