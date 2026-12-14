package drives

import (
	"context"
	"errors"
	"slices"

	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/engine/iosbackup"
	"github.com/xmhrnx/remanance/engine/scan"
	"github.com/xmhrnx/remanance/locales"
)

func (d *Drives) pickImage() {
	go func() {
		picked, err := files.Pick(context.Background(), d.m.App, files.PickOptions{Types: imageTypes})
		if d.pickFailed(err) || len(picked) == 0 {
			return
		}
		f := picked[0]
		d.m.App.Post(func() {
			defer f.Close()
			if f.Path == "" {
				d.pickErr = errNoPath
				return
			}
			d.pickErr = d.AddImage(f.Path)
		})
	}()
}

// pickBackup opens an iPhone backup from a folder the user picks: the
// backup itself, or the Backup folder of a copy kept elsewhere.
func (d *Drives) pickBackup() {
	opts := files.FolderOptions{Title: locales.T("drives.choose_an_iphone_or_ipad_backup")}
	go func() {
		dir, err := files.PickFolder(context.Background(), d.m.App, opts)
		if d.pickFailed(err) || dir == "" {
			return
		}
		b, err := iosbackup.ReadPicked(dir)
		d.m.App.Post(func() {
			if err != nil {
				d.pickErr = err
				return
			}
			info := iosbackup.Info(b)
			d.selected, d.pickErr = info.ID, nil
			for _, i := range slices.Concat(d.backups, d.m.Drives) {
				if i.ID == info.ID {
					return
				}
			}
			d.backups = append(d.backups, info)
		})
	}()
}

func (d *Drives) addImage(info disk.Info) {
	d.selected, d.pickErr = info.ID, nil
	for _, i := range d.images {
		if i.ID == info.ID {
			return
		}
	}
	d.images = append(d.images, info)
}

// pickFolder asks for a folder and scans what was deleted from it.
func (d *Drives) pickFolder() {
	go func() {
		dir, err := files.PickFolder(context.Background(), d.m.App, files.FolderOptions{Title: locales.T("drives.choose_a_folder_to_scan")})
		if d.pickFailed(err) || dir == "" {
			return
		}
		d.m.App.Post(func() {
			mode := scan.Quick
			if d.mode.Selected() == 1 {
				mode = scan.Deep
			}
			d.m.ScanFolder(dir, mode)
		})
	}()
}

// AddImage lists a disk image, as when one is opened with the app, and
// selects it.
func (d *Drives) AddImage(path string) error {
	dev, err := disk.OpenImage(path)
	if err != nil {
		return err
	}
	info := dev.Info()
	dev.Close()
	d.addImage(info)
	return nil
}

func (d *Drives) pickFailed(err error) bool {
	if err != nil && !errors.Is(err, files.ErrCanceled) {
		d.m.App.Post(func() { d.pickErr = err })
	}
	return err != nil
}
