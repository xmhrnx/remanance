package results

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/system/share"
	"github.com/xmhrnx/giode/v2/ui/components/checkbox"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/platform"
)

// RecoverDialog asks where to save the checked files, copies them and
// says how it went.
type RecoverDialog struct {
	m    *model.Model
	open bool
	dlg  *dialog.Dialog

	dest      *input.Input
	choose    *giode.ButtonElement
	folders   *checkbox.Checkbox
	start     *giode.ButtonElement
	cancel    *giode.ButtonElement
	stop      *giode.ButtonElement
	reveal    *giode.ButtonElement
	done      *giode.ButtonElement
	revealErr error
}

// Open shows the dialog for the checked files.
func (d *RecoverDialog) Open() {
	if !d.m.Recovering {
		d.m.Report, d.m.RecoverErr = nil, nil
	}
	d.revealErr = nil
	d.open = true
}

func (d *RecoverDialog) close() {
	d.open = false
	d.m.Report, d.m.RecoverErr = nil, nil
}

func (d *RecoverDialog) pickFolder() {
	opts := files.FolderOptions{
		Title:     locales.T("recoverdialog.where_should_the_recovered_files_go"),
		Directory: d.dest.Text(),
	}
	go func() {
		dir, err := files.PickFolder(context.Background(), d.m.App, opts)
		d.m.App.Post(func() { d.pickedFolder(dir, err) })
	}()
}

func (d *RecoverDialog) pickedFolder(dir string, err error) {
	if !d.open || d.m.Recovering || d.m.Report != nil || errors.Is(err, files.ErrCanceled) {
		return
	}
	d.m.RecoverErr = err
	if err == nil {
		d.dest.SetText(dir)
	}
}

func (d *RecoverDialog) validate(files int) error {
	var err error
	if platform.ChooseDestination {
		err = d.m.CheckDestination(d.dest.Text())
	}
	d.start.Disabled(err != nil || files == 0)
	return err
}

func (d *RecoverDialog) begin() {
	dir := d.dest.Text()
	if platform.ChooseDestination && d.m.CheckDestination(dir) != nil {
		return
	}
	sink, err := platform.Sink(dir)
	if err != nil {
		d.m.RecoverErr = err
		return
	}
	d.m.StartRecover(sink, d.folders.Checked())
}

func (d *RecoverDialog) show() {
	rep := d.m.Report
	if rep == nil {
		return
	}
	go func() {
		target := filepath.Join(rep.Location, "Recovery report.txt")
		if _, err := os.Stat(target); err != nil {
			target = rep.Location
		}
		err := share.Share(context.Background(), d.m.App, share.File{Path: target})
		d.m.App.Post(func() {
			if d.m.Report == rep {
				d.revealErr = err
			}
		})
	}()
}
