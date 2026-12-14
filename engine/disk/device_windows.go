//go:build windows

package disk

import (
	"encoding/binary"

	"strings"

	"golang.org/x/sys/windows"
)

func openHandle(path string, access uint32) (windows.Handle, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, err
	}
	return windows.CreateFile(p, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
}

func ioctl(h windows.Handle, code uint32, in []byte, out []byte) (int, error) {
	var n uint32
	var inp, outp *byte
	if len(in) > 0 {
		inp = &in[0]
	}
	if len(out) > 0 {
		outp = &out[0]
	}
	err := windows.DeviceIoControl(h, code, inp, uint32(len(in)), outp, uint32(len(out)), &n, nil)
	return int(n), err
}

func driveGeometry(h windows.Handle) (size int64, sector int, err error) {
	out := make([]byte, 256)
	if _, err = ioctl(h, ioctlDiskGetDriveGeometryEx, nil, out); err != nil {
		return 0, 0, err
	}
	sector = int(binary.LittleEndian.Uint32(out[20:]))
	size = int64(binary.LittleEndian.Uint64(out[24:]))
	return size, sector, nil
}

func storageDescriptor(h windows.Handle, info *Info) {
	query := make([]byte, 12) // StorageDeviceProperty, PropertyStandardQuery
	out := make([]byte, 1024)
	n, err := ioctl(h, ioctlStorageQueryProperty, query, out)
	if err != nil || n < 32 {
		return
	}
	str := func(at int) string {
		o := int(binary.LittleEndian.Uint32(out[at:]))
		if o == 0 || o >= n {
			return ""
		}
		end := o
		for end < n && out[end] != 0 {
			end++
		}
		return strings.TrimSpace(string(out[o:end]))
	}
	info.Removable = out[10] != 0
	vendor, product := str(12), str(16)
	info.Model = strings.TrimSpace(vendor + " " + product)
	info.Serial = str(24)
	info.Bus = windowsBusTypes[binary.LittleEndian.Uint32(out[28:])]
	if info.Bus == "USB" || info.Bus == "SD" || info.Bus == "MMC" {
		info.Removable = true
	}
}
