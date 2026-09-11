//go:build windows

package sourcedocs

// Windows temp directories often sit behind volume junctions. Leaf symlinks are
// already rejected; ancestor reparse points are not treated as path escape.
func hasRedirectingAncestor(string) bool {
	return false
}
