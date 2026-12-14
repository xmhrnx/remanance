package charts

import (
	"image"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/space"
	"github.com/xmhrnx/remanance/ui/components"
	"github.com/xmhrnx/remanance/ui/theme"
)

func (t *mapTile) draw(s giode.PressState) giode.RawFunc {
	n := t.node
	base := components.NodeColor(n, t.index)
	return func(gtx layout.Context) layout.Dimensions {
		size := gtx.Constraints.Max
		rad := gtx.Dp(theme.RadiusSmall / 2)
		bg := rgba(giode.Mix(base, "theme.surface", 0.55))
		if s.Hovered {
			bg = rgba(giode.Mix(base, "theme.surface", 0.7))
		}
		fill(gtx.Ops, image.Rectangle{Max: size}, rad, bg)
		if n.IsDir && size.X > 24 && size.Y > 24 {
			drawSubtiles(gtx, n, base)
		}
		if t.selected {
			defer clip.UniformRRect(image.Rectangle{Max: size}, rad).Push(gtx.Ops).Pop()
			paintStroke(gtx.Ops, clip.UniformRRect(image.Rectangle{Max: size}, rad).Path(gtx.Ops), float32(gtx.Dp(4)), rgba("theme.text"))
		}
		return layout.Dimensions{Size: size}
	}
}

func drawSubtiles(gtx layout.Context, n *space.Node, base string) {
	size := gtx.Constraints.Max
	// The folder's own contents, inset below its label.
	inset := gtx.Dp(3)
	top := gtx.Dp(20)
	if size.X < 80 || size.Y < 48 {
		top = inset
	}
	area := image.Rect(inset, top, size.X-inset, size.Y-inset)
	kids := n.Children[:min(len(n.Children), 60)]
	sub := space.Layout(kids, space.Rect{X: float64(area.Min.X), Y: float64(area.Min.Y), W: float64(area.Dx()), H: float64(area.Dy())})
	g := gtx.Dp(1)
	for j, tl := range sub {
		r := image.Rect(int(tl.X), int(tl.Y), int(tl.X+tl.W)-g, int(tl.Y+tl.H)-g)
		if r.Dx() < 1 || r.Dy() < 1 {
			continue
		}
		c := base
		if !tl.Node.IsDir {
			c = components.NodeColor(tl.Node, j)
		}
		mix := 0.78 + 0.06*float64(j%3)
		fill(gtx.Ops, r, gtx.Dp(2), rgba(giode.Mix(c, "theme.surface", mix)))
	}
}
