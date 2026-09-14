//go:build linux

package platform

import "os"

// nvidiaPresent reports whether an NVIDIA kernel interface is visible.
// Tests may replace this function.
var nvidiaPresent = detectNVIDIA

func detectNVIDIA() bool {
	if _, err := os.Stat("/proc/driver/nvidia/version"); err == nil {
		return true
	}
	if _, err := os.Stat("/dev/nvidia0"); err == nil {
		return true
	}
	return false
}

// PrepareLinuxSession sets desktop-integration defaults for GTK/WebKit on
// Linux. It prefers the session's xdg-desktop-portal (KDE Plasma, GNOME,
// and others) for file dialogs, and it disables WebKit's dma-buf renderer
// on NVIDIA where that path often crashes under Plasma Wayland.
//
// Existing environment values always win so users and packagers can override.
func PrepareLinuxSession() {
	if _, ok := os.LookupEnv("GTK_USE_PORTAL"); !ok {
		_ = os.Setenv("GTK_USE_PORTAL", "1")
	}
	if _, ok := os.LookupEnv("WEBKIT_DISABLE_DMABUF_RENDERER"); !ok && nvidiaPresent() {
		_ = os.Setenv("WEBKIT_DISABLE_DMABUF_RENDERER", "1")
	}
}
