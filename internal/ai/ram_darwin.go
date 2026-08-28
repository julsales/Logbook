//go:build darwin

package ai

import "golang.org/x/sys/unix"

func defaultReadRAMGB() (float64, error) {
	n, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 0, err
	}
	return float64(n) / (1024 * 1024 * 1024), nil
}
