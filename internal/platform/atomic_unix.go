//go:build !windows

package platform

import "os"

func replaceFile(from string, to string) error {
	return os.Rename(from, to)
}

func syncParentDirectory(path string) error {
	dir, err := os.Open(path)
	if err != nil {
		return err
	}
	defer dir.Close()
	return dir.Sync()
}
