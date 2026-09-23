package platform

import (
	"fmt"
	"os"
)

// OpenRegularNoFollow opens path for reading without following a final symlink
// and rejects non-regular files such as directories and devices.
func OpenRegularNoFollow(path string) (*os.File, error) {
	f, err := OpenNoFollow(path)
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	if !info.Mode().IsRegular() {
		_ = f.Close()
		return nil, fmt.Errorf("not a regular file")
	}
	return f, nil
}
