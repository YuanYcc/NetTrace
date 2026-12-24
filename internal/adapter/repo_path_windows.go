//go:build windows

package adapter

import (
	"golang.org/x/sys/windows"
	"path/filepath"
)

func localRepoDrive(p string) bool {
	volume := filepath.VolumeName(p)
	if len(volume) != 2 || volume[1] != ':' {
		return false
	}
	root, e := windows.UTF16PtrFromString(volume + `\`)
	if e != nil {
		return false
	}
	switch windows.GetDriveType(root) {
	case windows.DRIVE_FIXED, windows.DRIVE_REMOVABLE, windows.DRIVE_RAMDISK:
		return true
	}
	return false
}
