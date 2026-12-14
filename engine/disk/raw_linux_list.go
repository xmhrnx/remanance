//go:build linux

package disk

import (
	"os"
	"path/filepath"

	"strconv"
	"strings"
)

func sysRead(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

func listPhysical() ([]Info, error) {
	entries, err := os.ReadDir("/sys/block")
	if err != nil {
		return nil, err
	}
	mounts, names := linuxMounts(), labels()
	var out []Info
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, "ram") || strings.HasPrefix(name, "zram") || strings.HasPrefix(name, "dm-") {
			continue
		}
		base := "/sys/block/" + name
		sectors, _ := strconv.ParseInt(sysRead(base+"/size"), 10, 64)
		if sectors == 0 {
			continue
		}
		info := Info{
			ID:         "/dev/" + name,
			Path:       "/dev/" + name,
			Kind:       KindPhysical,
			Size:       sectors * 512, // sysfs always counts 512-byte units
			SectorSize: 512,
			Removable:  sysRead(base+"/removable") == "1",
			Mounts:     mounts[name],
		}
		if ss, _ := strconv.Atoi(sysRead(base + "/queue/logical_block_size")); ss > 0 {
			info.SectorSize = ss
		}
		info.Model = strings.TrimSpace(sysRead(base+"/device/vendor") + " " + sysRead(base+"/device/model"))
		info.Serial = sysRead(base + "/device/serial")
		link, _ := filepath.EvalSymlinks(base)
		switch {
		case strings.HasPrefix(name, "loop"):
			info.Bus = "Loop"
			if back := sysRead(base + "/loop/backing_file"); back != "" {
				info.Model = filepath.Base(back)
			}
		case strings.Contains(link, "/usb"):
			info.Bus = "USB"
			info.Removable = true
		case strings.HasPrefix(name, "nvme"):
			info.Bus = "NVMe"
		case strings.HasPrefix(name, "mmcblk"):
			info.Bus = "SD"
			info.Removable = true
		default:
			info.Bus = "SATA"
		}
		for _, m := range info.Mounts {
			if m == "/" {
				info.System = true
			}
		}
		info.Name = info.Model
		if info.Name == "" {
			info.Name = name
		}
		out = append(out, info)
		out = append(out, partitions(name, info, mounts, names)...)
	}
	return out, nil
}
