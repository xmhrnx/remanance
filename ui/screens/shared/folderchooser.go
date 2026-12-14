package shared

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/giode/v2/ui/components/input"
	"github.com/xmhrnx/remanance/locales"
	"github.com/xmhrnx/remanance/ui/model"
	"github.com/xmhrnx/remanance/ui/platform"
)

// FolderChooser offers the user's folders and drives as cards, the
// system's folder picker where there is one, and a field for a path.
type FolderChooser struct {
	m      *model.Model
	scope  string
	pick   func(string)
	path   *input.Input
	submit *giode.ButtonElement
	err    string
	places []platform.Place
	listed time.Time
}

func (c *FolderChooser) typed() {
	p := c.path.Text()
	if info, err := os.Stat(p); err != nil || !info.IsDir() {
		c.err = locales.T("folderchooser.there_s_no_folder_at_that")
		return
	}
	c.err = ""
	c.pick(p)
}

func (c *FolderChooser) browse(giode.ClickEvent) {
	go func() {
		dir, err := files.PickFolder(context.Background(), c.m.App, files.FolderOptions{})
		c.m.App.Post(func() {
			switch {
			case errors.Is(err, files.ErrCanceled):
				return
			case err != nil:
				c.err = err.Error()
			case dir != "":
				c.err = ""
				c.pick(dir)
			}
		})
	}()
}

func (c *FolderChooser) refreshPlaces() {
	if time.Since(c.listed) > 5*time.Second {
		c.places, c.listed = platform.Places(), time.Now()
	}
}

func (c *FolderChooser) selectPlace(path string) func(giode.ClickEvent) {
	return func(giode.ClickEvent) { c.err = ""; c.pick(path) }
}
