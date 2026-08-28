//go:build windows

package ai

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

func defaultReadRAMGB() (float64, error) {
	var memStatus windows.MemoryStatusEx
	memStatus.Length = uint32(unsafe.Sizeof(memStatus))
	if err := windows.GlobalMemoryStatusEx(&memStatus); err != nil {
		return 0, err
	}
	return float64(memStatus.TotalPhys) / (1024 * 1024 * 1024), nil
}
