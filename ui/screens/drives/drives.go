package drives

import (
	"errors"
	"strings"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/iconbutton"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/giode/v2/ui/components/scroll"
	"github.com/xmhrnx/giode/v2/ui/components/segmented"
	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/engine/iosbackup"
	"github.com/xmhrnx/remanance/engine/scan"
	"github.com/xmhrnx/remanance/ui/model"
)

// imageTypes are the disk image files offered when opening one.
var imageTypes = []string{"img", "dd", "raw", "bin", "iso", "dmg", "001", "image"}

// Drives lists the drives and disk images to scan, and starts the scan.
type Drives struct {
	m        *model.Model
	selected string // the chosen drive's ID
	images   []disk.Info
	backups  []disk.Info // backups opened from a folder the user picked
	pickErr  error
	// elevating is set while the system asks for administrator rights.
	elevating bool

	mode  *segmented.Control
	start *giode.ButtonElement
	// password and unlock ask for an encrypted backup's password.
	password *input.Input
	unlock   *giode.ButtonElement
	refresh  *iconbutton.Button
	elevate  *giode.ButtonElement
	view     *scroll.Scroll
}

func (d *Drives) chosen() (disk.Info, bool) {
	for _, l := range [][]disk.Info{d.images, d.backups, d.m.Drives} {
		for _, i := range l {
			if i.ID == d.selected {
				return i, true
			}
		}
	}
	return disk.Info{}, false
}

func (d *Drives) startScan() {
	info, ok := d.chosen()
	if !ok {
		return
	}
	mode := scan.Quick
	if d.mode.Selected() == 1 {
		mode = scan.Deep
	}
	d.m.Open(info, func() {
		d.m.Within = ""
		d.m.StartScan(mode)
	})
}

// unlockBackup scans the chosen encrypted backup with the password
// typed.
func (d *Drives) unlockBackup() {
	info, ok := d.chosen()
	if !ok || !isBackup(info) || d.password.Text() == "" || d.m.Opening {
		return
	}
	iosbackup.SetPassword(strings.TrimPrefix(info.ID, "iosbackup:"), d.password.Text())
	d.startScan()
}

// needsPassword tells whether err asks for an encrypted backup's
// password.
func needsPassword(err error) bool {
	return errors.Is(err, iosbackup.ErrPassword) || errors.Is(err, iosbackup.ErrWrongPassword)
}

// isBackup tells the iPhone backups apart from drives.
func isBackup(info disk.Info) bool { return strings.HasPrefix(info.ID, "iosbackup:") }
