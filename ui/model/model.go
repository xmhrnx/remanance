// Package model holds what the app shows and runs the engine's jobs on
// background goroutines. Fields are changed only on the UI goroutine:
// jobs hand results back through App.Post.
package model

import (
	"context"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/engine/fsys"
	"github.com/xmhrnx/remanance/engine/recovery"
	"github.com/xmhrnx/remanance/engine/scan"
)

// Screen is the page on show.
type Screen int

const (
	ScreenDrives Screen = iota
	ScreenScan
	ScreenResults
)

// Model is the whole app's state.
type Model struct {
	App    *giode.App
	Screen Screen
	// Tool is the tool on show; Screen is the recovery tool's page.
	Tool Tool

	// The other tools
	Space  SpaceState
	Clean  CleanState
	Dupes  DupesState
	Rename RenameState

	// Drives
	Drives        []disk.Info
	DrivesLoading bool
	DrivesErr     error
	// NeedsAdmin is set when a drive couldn't be opened for lack of
	// rights, so the app offers to restart with them.
	NeedsAdmin bool
	Opening    bool
	OpenErr    error

	// The scan
	Source disk.Info
	Dev    disk.Device
	Mode   scan.Mode
	// Within is the folder the scan is limited to, slash-separated from
	// the top of the drive; "" scans all of it.
	Within   string
	Progress scan.Progress
	Scanning bool
	ScanErr  error
	Result   *scan.Result
	cancel   context.CancelFunc

	// Browsing the results
	Roots   []*Node
	Folder  *Node
	Preview *fsys.Entry
	// Checked records explicit choices. A false entry excludes a child
	// of a checked folder, while a missing entry inherits its parent.
	Checked  map[*fsys.Entry]bool
	Filter   Filter
	Order    Order
	rowCache []*fsys.Entry
	rowKey   rowKey

	// Recovery
	Recovering bool
	RecoverP   recovery.Progress
	Report     *recovery.Report
	RecoverErr error
	recCancel  context.CancelFunc

	// Changed is called after a job changes the model, for views that
	// cache what they show.
	Changed func()
}

// New returns an empty model for app.
func New(app *giode.App) *Model {
	return &Model{App: app, Checked: map[*fsys.Entry]bool{}, Mode: scan.Quick,
		Dupes: DupesState{Similar: true, Threshold: 6, Remove: map[string]bool{}}}
}

// changed tells the views the model moved on.
func (m *Model) changed() {
	// A scan with no volumes has a valid zero rowKey.
	m.rowCache = nil
	m.rowKey = rowKey{}
	if m.Changed != nil {
		m.Changed()
	}
}

// Close stops background jobs and releases the open device at shutdown.
func (m *Model) Close() {
	m.closeSource()
	m.CancelSpace()
	m.CancelDupes()
	m.CancelCleanup()
}
