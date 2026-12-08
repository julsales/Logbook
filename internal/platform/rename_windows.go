//go:build windows

package platform

// MoveFileEx without MOVEFILE_REPLACE_EXISTING fails on an existing file.
func renameNoReplace(from string, to string) error {
	return publishNewFile(from, to)
}
