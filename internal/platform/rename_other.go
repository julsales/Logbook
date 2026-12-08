//go:build !linux && !windows

package platform

func renameNoReplace(from string, to string) error {
	return linkThenRemove(from, to)
}
