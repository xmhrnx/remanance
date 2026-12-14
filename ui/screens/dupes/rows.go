package dupes

import (
	"path/filepath"

	"github.com/xmhrnx/remanance/engine/dupes"
)

// visible flattens the groups the filter shows into rows, again only
// when they change.
func (d *Dupes) visible() []dupeRow {
	gs := d.m.Dupes.Groups
	show := d.show.Selected()
	if len(gs) == len(d.rowsFor) && (len(gs) == 0 || &gs[0] == &d.rowsFor[0]) && show == d.rowsOf && d.rows != nil && sameSizes(gs, d.rowsFor) {
		return d.rows
	}
	d.rows = d.rows[:0]
	for gi, g := range gs {
		if show == 1 && g.Kind != dupes.Exact || show == 2 && g.Kind == dupes.Exact {
			continue
		}
		d.rows = append(d.rows, dupeRow{gi, -1})
		for fi := range g.Files {
			d.rows = append(d.rows, dupeRow{gi, fi})
		}
	}
	d.rowsFor, d.rowsOf = gs, show
	return d.rows
}

func sameSizes(a, b []dupes.Group) bool {
	for i := range a {
		if len(a[i].Files) != len(b[i].Files) {
			return false
		}
	}
	return true
}

func isPicture(p string) bool {
	switch filepath.Ext(p) {
	case ".jpg", ".jpeg", ".png", ".gif", ".JPG", ".JPEG", ".PNG", ".GIF", ".bmp", ".webp":
		return true
	}
	return false
}

func (d *Dupes) rowCount() int { return len(d.visible()) }
