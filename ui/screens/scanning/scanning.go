package scanning

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/scan"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/components/charts"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/shared"
)

// Scanning shows a scan in progress: the ring, what's been found, and
// the sector map filling in.
type Scanning struct {
	m    *model.Model
	ring charts.ProgressRing
	stop *giode.ButtonElement
	view *scroll.Scroll
}

func badLine(n int64) string {
	if n == 0 {
		return ""
	}
	return locales.T("scanning.unreadable", "size", recovery.FormatBytes(n))
}

func (s *Scanning) title() string {
	mode := locales.T("scanning.quick_scan")
	if s.m.Mode == scan.Deep {
		mode = locales.T("scanning.deep_scan")
	}
	return locales.T("scanning.mode_of", "mode", mode, "name", s.m.SourceName())
}

func (s *Scanning) reading() string {
	// The size of a collection of files isn't known until they're listed.
	if s.m.Source.Kind == disk.KindFiles {
		return locales.T("scanning.reading_only_nothing_is_written")
	}
	return locales.T("scanning.reading_size", "size", recovery.FormatBytes(s.m.Source.Size))
}

func (s *Scanning) current() int {
	if !s.m.Scanning {
		return -1
	}
	return s.m.Progress.Current
}

func (s *Scanning) speed() string {
	p := s.m.Progress
	if p.Phase != scan.PhaseSectors || p.Speed <= 0 {
		return ""
	}
	return locales.T("scanning.speed", "read", recovery.FormatBytes(p.Position), "size", recovery.FormatBytes(p.Total),
		"speed", recovery.FormatBytes(int64(p.Speed)), "left", shared.Friendly(p.Remaining))
}
