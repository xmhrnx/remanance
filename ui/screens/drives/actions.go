package drives

import (
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/elevate"
	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/locales"
)

func (d *Drives) restartElevated() {
	if d.elevating {
		return
	}
	d.elevating = true
	// The platform prompt can block until the user answers.
	go func() {
		err := elevate.Restart(d.m.App)
		d.m.App.Post(func() {
			d.elevating = false
			if err != nil && !errors.Is(err, elevate.ErrDeclined) {
				d.pickErr = err
			}
		})
	}()
}

func (d *Drives) syncControls() {
	if _, ok := d.chosen(); !ok {
		d.selected = ""
		// Preselect the first drive that isn't the system's.
		for _, i := range d.m.Drives {
			if !i.System && i.Kind != disk.KindVolume {
				d.selected = i.ID
				break
			}
		}
	}
	_, ok := d.chosen()
	d.start.Disabled(!ok || d.m.Opening)
	if d.m.Opening {
		d.start.Label(locales.T("drives.opening"))
	} else {
		d.start.Label(locales.T("drives.start_scan"))
	}

	d.elevate.Disabled(d.elevating)
	if d.elevating {
		d.elevate.Label(locales.T("drives.waiting_for_permission"))
	} else {
		d.elevate.Label(locales.T("drives.restart_as_administrator"))
	}
	d.unlock.Disabled(d.m.Opening)
	if d.m.Opening {
		d.unlock.Label(locales.T("drives.unlocking"))
	} else {
		d.unlock.Label(locales.T("drives.unlock"))
	}
}

func (d *Drives) needsAdmin() bool { return d.m.NeedsAdmin && !elevate.IsElevated() }

func (d *Drives) selectDrive(id string) func(giode.ClickEvent) {
	return func(e giode.ClickEvent) {
		d.selected = id
		if e.Clicks == 2 {
			d.startScan()
		}
	}
}
