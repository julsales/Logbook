package platform

import (
	"fmt"
	"io"
	"os"
)

// PackagingSmokeEnv is the process environment flag that asks Logbook to
// exit after Linux desktop session setup, without opening a window.
const PackagingSmokeEnv = "LOGBOOK_PACKAGING_SMOKE"

// PackagingSmokeRequested reports whether this process should run the
// packaging smoke path instead of the GUI.
func PackagingSmokeRequested() bool {
	return os.Getenv(PackagingSmokeEnv) == "1"
}

// RunPackagingSmoke applies Linux desktop defaults and writes a stable
// success line. AppImage CI uses this so a FUSE-less extract-and-run can
// prove the bundled binary starts without needing a display.
func RunPackagingSmoke(w io.Writer) error {
	PrepareLinuxSession()
	_, err := fmt.Fprintln(w, "logbook packaging smoke ok")
	return err
}
