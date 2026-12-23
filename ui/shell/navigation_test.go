package shell_test

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui"
	"github.com/xmhrnx/giode/v2/ui/elements"
	"github.com/xmhrnx/remanance/engine/scan"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/icons"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/shell"
	"github.com/xmhrnx/remanance/ui/theme"
)

// Exercise both breakpoints without opening a window or scanning the host.
func TestNavigation(t *testing.T) {
	theme.LoadFonts()
	theme.Apply()
	icons.Register()

	headings := map[model.Tool]string{
		model.ToolRecover: "drives.choose_where_to_look",
		model.ToolSpace:   "space.see_what_fills_your_drive",
		model.ToolClean:   "cleanup.free_up_space",
		model.ToolDupes:   "dupes.find_duplicates_and_look_alikes",
		model.ToolRename:  "rename.rename_many_files_at_once",
	}
	for _, tc := range []struct {
		name       string
		width      int
		horizontal bool
	}{
		{"rail", 1280, false},
		{"tabs", 420, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := new(giode.App)
			m := model.New(app)
			t.Cleanup(m.Close)
			m.Clean.Looked = true
			m.Tool = model.ToolSpace
			s := shell.New(app, m)
			frame := func() []giode.SemanticNode {
				elements.BeginSemantics()
				ui.Frame(layout.Context{
					Ops:         new(op.Ops),
					Constraints: layout.Exact(image.Pt(tc.width, 820)),
				}, s.View())
				return elements.EndSemantics()
			}

			nodes := frame()
			first := requireNode(t, nodes, giode.SemanticButton, model.Tools[0].Label)
			last := requireNode(t, nodes, giode.SemanticButton, model.Tools[len(model.Tools)-1].Label)
			if horizontal := first.Bounds.Min.Y == last.Bounds.Min.Y; horizontal != tc.horizontal {
				t.Fatalf("unexpected navigation layout at width %d: first %v, last %v", tc.width, first.Bounds, last.Bounds)
			}

			for _, tool := range model.Tools {
				button := requireNode(t, nodes, giode.SemanticButton, tool.Label)
				clicker, ok := button.Target.(interface{ Click() })
				if !ok {
					t.Fatalf("navigation button %q cannot be clicked", tool.Label)
				}
				clicker.Click()
				nodes = frame()
				if tool.Tool == model.ToolSettings {
					requireNode(t, nodes, giode.SemanticButton, "Check for updates")
				} else {
					requireNode(t, nodes, giode.SemanticText, locales.T(headings[tool.Tool]))
				}
			}

			m.Tool, m.Screen, m.Mode = model.ToolRecover, model.ScreenScan, scan.Deep
			m.Progress = scan.Progress{Phase: scan.PhaseSectors, Fraction: 0.25}
			requireNode(t, frame(), giode.SemanticText, "25%")

			m.Screen = model.ScreenResults
			m.Result = new(scan.Result)
			requireNode(t, frame(), giode.SemanticText, locales.T("results.nothing_was_found"))
		})
	}
}

func requireNode(t *testing.T, nodes []giode.SemanticNode, kind giode.SemanticKind, label string) giode.SemanticNode {
	t.Helper()
	for _, n := range nodes {
		if n.Kind == kind && n.Label == label && !n.Bounds.Empty() {
			return n
		}
	}
	t.Fatalf("missing %s %q", kind, label)
	return giode.SemanticNode{}
}
