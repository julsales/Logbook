//go:build !linux

package platform

// PrepareLinuxSession is a no-op on non-Linux platforms.
func PrepareLinuxSession() {}
