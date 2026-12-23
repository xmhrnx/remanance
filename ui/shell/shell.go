// Package shell coordinates navigation between DataDoc's tools.
package shell

import (
	"github.com/xmhrnx/remanance/internal/selfupdate"
	"runtime"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/screens/cleanup"
	"github.com/xmhrnx/remanance/ui/screens/drives"
	"github.com/xmhrnx/remanance/ui/screens/dupes"
	"github.com/xmhrnx/remanance/ui/screens/rename"
	"github.com/xmhrnx/remanance/ui/screens/results"
	"github.com/xmhrnx/remanance/ui/screens/scanning"
	"github.com/xmhrnx/remanance/ui/screens/space"
)

// Desktop is true where the window draws its own title bar.
const Desktop = runtime.GOOS == "windows" || runtime.GOOS == "darwin" || runtime.GOOS == "linux"

// Shell keeps each tool's state when switching pages or resizing the window.
type Shell struct {
	m       *model.Model
	bar     *giode.TitleBarElement
	mode    *giode.IconButtonElement
	rail    []giode.Element
	tabs    []giode.Element
	drives  *drives.Drives
	scan    *scanning.Scanning
	results *results.Results
	space   *space.Space
	clean   *cleanup.Cleanup
	dupes   *dupes.Dupes
	rename  *rename.Rename
}

// New builds the frame around m.
func New(app *giode.App, m *model.Model) *Shell {
	s := &Shell{
		m:       m,
		drives:  drives.NewDrives(m),
		scan:    scanning.NewScanning(m),
		results: results.NewResults(m),
		space:   space.NewSpace(m),
		clean:   cleanup.NewCleanup(m),
		dupes:   dupes.NewDupes(m),
		rename:  rename.NewRename(m),
	}
	if Desktop {
		s.initTitleBar(app)
	}
	s.initNavigation()
	return s
}

// OpenImage lists a disk image given on the command line.
func (s *Shell) OpenImage(path string) error { return s.drives.AddImage(path) }

func (s *Shell) selectTool(tool model.Tool) func(giode.ClickEvent) {
	return func(giode.ClickEvent) { s.m.Tool = tool }
}

// Defer building the page until the responsive layout has chosen a breakpoint.
func (s *Shell) page() func() giode.Element {
	switch s.m.Tool {
	case model.ToolSettings:
		return func() giode.Element {
			return giode.Stack(giode.Styles{Width: -1, Gap: 16, Padding: giode.UniformInset(18)},
				giode.Text("Settings", giode.Styles{FontSize: 22, FontWeight: giode.FontWeightSemiBold}),
				selfupdate.Updates.Panel())
		}
	case model.ToolSpace:
		return s.space.View
	case model.ToolClean:
		return s.clean.View
	case model.ToolDupes:
		return s.dupes.View
	case model.ToolRename:
		return s.rename.View
	}
	switch s.m.Screen {
	case model.ScreenScan:
		return s.scan.View
	case model.ScreenResults:
		return s.results.View
	}
	return s.drives.View
}

func toggleMode() {
	giode.ToggleMode()
	giode.InvalidateCaches()
}

func modeIcon() string {
	if giode.CurrentMode() == giode.ModeDark {
		return "sun"
	}
	return "moon"
}

func titleBarVariant() giode.TitleBarVariant {
	if runtime.GOOS == "darwin" {
		return giode.TitleBarMac
	}
	return giode.TitleBarWindows
}
