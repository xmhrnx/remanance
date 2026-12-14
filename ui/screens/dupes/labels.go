package dupes

import (
	"fmt"
	"time"

	"github.com/xmhrnx/remanance/engine/dupes"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/trash"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

func (d *Dupes) summary() string {
	groups := d.m.Dupes.Groups
	var wasted int64
	for _, g := range groups {
		wasted += g.Wasted()
	}
	return locales.T("dupes.summary", "groups", shared.Count(len(groups), "group"), "size", recovery.FormatBytes(wasted))
}

func removalLabel(removing bool) string {
	if removing {
		return locales.T("dupes.removing")
	}
	if !trash.Supported {
		return locales.T("dupes.delete")
	}
	return locales.T("dupes.move_to_trash")
}

func selectionSummary(n int, size int64) string {
	return locales.T("dupes.checked", "files", shared.Count(n, "file"), "size", recovery.FormatBytes(size))
}

func progressDetails(p dupes.Progress) (float32, string) {
	if p.Of <= 0 {
		return 0, locales.T("dupes.listed", "files", shared.Count(p.Files, "file"))
	}
	return float32(p.Done) / float32(p.Of), locales.T("dupes.progress", "done", p.Done, "of", p.Of, "groups", shared.Count(p.Groups, "group"))
}

func fileFacts(f dupes.File) string {
	facts := []string{recovery.FormatBytes(f.Size)}
	if f.Width > 0 {
		facts = append(facts, fmt.Sprintf("%d×%d", f.Width, f.Height))
	}
	return shared.Join(append(facts, f.Modified.Format("Jan 2, 2006")))
}

func groupDetails(g dupes.Group) (string, string, string) {
	icon, color := "copy", "theme.info"
	detail := locales.T("dupes.copies_each", "copies", shared.Count(len(g.Files), "copy"), "size", recovery.FormatBytes(g.Files[0].Size))
	switch g.Kind {
	case dupes.SimilarPhoto:
		icon, color = "picture", "#E58FB0"
		detail = shared.Count(len(g.Files), "photo")
		if g.Distance == 0 {
			detail = locales.T("dupes.same_picture", "photos", detail)
		}
	case dupes.SimilarVideo:
		icon, color = "video", "#A98BF0"
		detail = locales.T("dupes.videos_long", "videos", shared.Count(len(g.Files), "video"), "length", g.Files[0].Duration.Round(time.Second))
	}
	return icon, color, detail
}
