package platform

import (
	"fmt"
	"io"
	"os"
)

// PackagingSmokeEnv is the process environment flag that asks Logbook to
// exit after desktop session setup, without opening a window.
const PackagingSmokeEnv = "LOGBOOK_PACKAGING_SMOKE"

// PackagingSmokeRequested reports whether this process should run the
// packaging smoke path instead of the GUI.
func PackagingSmokeRequested() bool {
	return os.Getenv(PackagingSmokeEnv) == "1"
}

// RunPackagingSmoke applies desktop defaults and writes a stable success
// line. Linux AppImage and Windows exe CI use this so a packaged binary
// can prove it starts without opening a window.
func RunPackagingSmoke(w io.Writer) error {
	PrepareLinuxSession()
	_, err := fmt.Fprintln(w, "logbook packaging smoke ok")
	return err
}
