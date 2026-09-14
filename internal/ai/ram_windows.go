//go:build windows

package ai

import (
	"fmt"
	"syscall"
	"unsafe"
)

// memoryStatusEx matches Win32 MEMORYSTATUSEX. golang.org/x/sys/windows v0.45
// does not export GlobalMemoryStatusEx, so the probe calls kernel32 directly.
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

var procGlobalMemoryStatusEx = syscall.NewLazyDLL("kernel32.dll").NewProc("GlobalMemoryStatusEx")

func defaultReadRAMGB() (float64, error) {
	var memStatus memoryStatusEx
	memStatus.Length = uint32(unsafe.Sizeof(memStatus))
	r1, _, err := procGlobalMemoryStatusEx.Call(uintptr(unsafe.Pointer(&memStatus)))
	if r1 == 0 {
		if err != nil {
			return 0, err
		}
		return 0, fmt.Errorf("GlobalMemoryStatusEx failed")
	}
	return ramBytesToGB(memStatus.TotalPhys), nil
}
