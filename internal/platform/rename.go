package platform

import (
	"errors"
	"fmt"
	"os"
)

// RenameNoReplace moves a file to a path that must not exist yet. Unlike
// os.Rename it never replaces a file that appeared at the destination: it
// then fails with an error matching fs.ErrExist and changes nothing.
func RenameNoReplace(from string, to string) error {
	return renameNoReplace(from, to)
}

// linkThenRemove is the portable no-replace move: a hard link fails on an
// existing destination, and the source name goes only once the link exists.
func linkThenRemove(from string, to string) error {
	if err := os.Link(from, to); err != nil {
		return err
	}
	if err := os.Remove(from); err != nil {
		return errors.Join(fmt.Errorf("remove moved file's old name: %w", err), os.Remove(to))
	}
	return nil
}
