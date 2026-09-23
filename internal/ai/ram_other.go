//go:build !linux && !darwin && !windows

package ai

import "errors"

func defaultReadRAMGB() (float64, error) {
	return 0, errors.New("system ram probe is not implemented on this platform")
}
