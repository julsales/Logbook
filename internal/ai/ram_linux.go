//go:build linux

package ai

import "os"

func defaultReadRAMGB() (float64, error) {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, err
	}
	return parseMeminfoTotalGB(data)
}
