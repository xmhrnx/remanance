package shared

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/dialog"
)

// Confirm asks before something that can't easily be taken back.
type Confirm struct {
	open           bool
	dlg            *dialog.Dialog
	title, message string
	yes, no        *giode.ButtonElement
	action         func()
}

// Ask shows the dialog; action runs if the user agrees.
func (c *Confirm) Ask(title, message, yes string, action func()) {
	c.title, c.message, c.action = title, message, action
	c.yes.Label(yes)
	c.open = true
}

func (c *Confirm) close() { c.open, c.action = false, nil }

func (c *Confirm) accept() {
	action := c.action
	c.close()
	if action != nil {
		action()
	}
}
