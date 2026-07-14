//go:build !windows

package platform

import "os"

func replaceFile(from string, to string) error {
	return os.Rename(from, to)
}
