package components

import (
	"strings"

	"github.com/xmhrnx/remanance/engine/disk"
	"github.com/xmhrnx/remanance/locales"
)

// DriveIcon picks the icon for a drive from how it's attached.
func DriveIcon(info disk.Info) string {
	bus := strings.ToLower(info.Bus)
	switch {
	case info.Kind == disk.KindImage:
		return "disc"
	case info.Kind == disk.KindFiles, bus == locales.T("drivecard.internal_with_root"):
		return "phone"
	case strings.Contains(bus, "sd") && info.Removable, strings.Contains(bus, "mmc"):
		return "sdcard"
	case info.Kind == disk.KindUSB || strings.Contains(bus, "usb"):
		return "usb"
	}
	return "drive"
}
