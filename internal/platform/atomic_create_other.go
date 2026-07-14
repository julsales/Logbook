//go:build !linux && !windows

package platform

import "os"

func publishNewFile(from string, to string) error {
	return os.Link(from, to)
}
