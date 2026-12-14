package charts

import (
	"image"
	"image/color"
	"math"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/scan"
)

// CellColor is the color a sector map cell is drawn in.
func CellColor(c scan.Cell) string {
	switch c {
	case scan.CellRead:
		return giode.Mix("theme.text", "theme.surface", 0.30)
	case scan.CellMetadata:
		return "theme.info"
	case scan.CellFound:
		return "theme.primary"
	case scan.CellBad:
		return "theme.danger"
	}
	return giode.Mix("theme.text", "theme.surface", 0.05)
}

const readingColor = "#FFD27A"

func drawSectors(cells []scan.Cell, cols, current int) giode.RawFunc {
	return func(gtx layout.Context) layout.Dimensions {
		n := scan.MapCells
		rows := (n + cols - 1) / cols
		gap := gtx.Dp(2)
		w := gtx.Constraints.Max.X
		cell := max(2, (w-gap*(cols-1))/cols)
		h := rows*(cell+gap) - gap
		var palette [scan.CellBad + 1]color.NRGBA
		for i := range palette {
			palette[i] = rgba(CellColor(scan.Cell(i)))
		}
		r := gtx.Dp(1)
		for i := range n {
			c := scan.CellUnread
			if i < len(cells) {
				c = cells[i]
			}
			x, y := (i%cols)*(cell+gap), (i/cols)*(cell+gap)
			rect := image.Rect(x, y, x+cell, y+cell)
			fill(gtx.Ops, rect, r, palette[c])
		}
		if current >= 0 && current < n {
			// Once a second, fading between the cell's own color and a
			// bright amber a little larger than the cell.
			t := float64(gtx.Now.UnixMilli()%1000) / 1000
			on := float32(0.5 + 0.5*math.Cos(2*math.Pi*t))
			x, y := (current%cols)*(cell+gap), (current/cols)*(cell+gap)
			grow := gtx.Dp(1)
			rect := image.Rect(x-grow, y-grow, x+cell+grow, y+cell+grow)
			fill(gtx.Ops, rect, r+grow, withAlpha(rgba(readingColor), on))
			gtx.Execute(op.InvalidateCmd{})
		}
		return layout.Dimensions{Size: image.Pt(w, h)}
	}
}
