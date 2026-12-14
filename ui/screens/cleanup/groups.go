package cleanup

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/cleanup"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

type groupRow struct {
	screen  *Cleanup
	group   cleanup.Group
	checked int
}

func (g groupRow) toggle(giode.ClickEvent) { g.screen.m.ToggleCleanGroup(g.group) }

func (g groupRow) expanded() bool { return g.screen.open[g.group.Kind] }

func (g groupRow) expand(giode.ClickEvent) { g.screen.open[g.group.Kind] = !g.expanded() }

func (g groupRow) status() string {
	if g.checked > 0 && g.checked < len(g.group.Items) {
		return locales.T("cleanup.checked_of", "n", g.checked, "of", len(g.group.Items))
	}
	return shared.Count(g.group.Files(), "file")
}

type itemRow struct {
	screen *Cleanup
	item   cleanup.Item
}

func (row itemRow) toggle(giode.ClickEvent) { row.screen.m.ToggleCleanItem(row.item.Path) }

func (row itemRow) location() string {
	if row.item.Kind == cleanup.Trash {
		return shared.Count(row.item.Files, "file")
	}
	return row.item.Path
}

func (row itemRow) facts() string {
	size := recovery.FormatBytes(row.item.Size)
	if row.item.Kind == cleanup.Installers || row.item.Kind == cleanup.OldDownloads {
		return shared.Join([]string{size, row.item.Modified.Format("Jan 2, 2006")})
	}
	return size
}
