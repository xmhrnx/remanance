package rename

import (
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/rename"
)

func (r *Rename) rowCount() int { return len(r.m.Rename.Plan) }

type fileRow struct {
	screen *Rename
	change rename.Change
}

func (row fileRow) toggle(giode.ClickEvent) {
	row.screen.m.ToggleRenameFile(row.change.Path)
}

func (row fileRow) oldName() string {
	state := &row.screen.m.Rename
	if state.Recursive {
		if rel, err := filepath.Rel(state.Dir, row.change.Path); err == nil {
			return rel
		}
	}
	return filepath.Base(row.change.Path)
}
