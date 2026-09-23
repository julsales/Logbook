//go:build linux

package platform

import (
	"os"
	"testing"
)

func TestPrepareLinuxSessionSetsPortalWhenUnset(t *testing.T) {
	t.Setenv("GTK_USE_PORTAL", "to-be-cleared")
	if err := os.Unsetenv("GTK_USE_PORTAL"); err != nil {
		t.Fatal(err)
	}
	nvidiaPresent = func() bool { return false }
	t.Cleanup(func() { nvidiaPresent = detectNVIDIA })

	PrepareLinuxSession()
	if got := os.Getenv("GTK_USE_PORTAL"); got != "1" {
		t.Fatalf("GTK_USE_PORTAL = %q, want 1", got)
	}
}

func TestPrepareLinuxSessionKeepsCallerPortal(t *testing.T) {
	t.Setenv("GTK_USE_PORTAL", "0")
	nvidiaPresent = func() bool { return false }
	t.Cleanup(func() { nvidiaPresent = detectNVIDIA })

	PrepareLinuxSession()
	if got := os.Getenv("GTK_USE_PORTAL"); got != "0" {
		t.Fatalf("GTK_USE_PORTAL = %q, want 0", got)
	}
}

func TestPrepareLinuxSessionDisablesDmaBufOnNVIDIA(t *testing.T) {
	if err := os.Unsetenv("WEBKIT_DISABLE_DMABUF_RENDERER"); err != nil {
		t.Fatal(err)
	}
	nvidiaPresent = func() bool { return true }
	t.Cleanup(func() { nvidiaPresent = detectNVIDIA })

	PrepareLinuxSession()
	if got := os.Getenv("WEBKIT_DISABLE_DMABUF_RENDERER"); got != "1" {
		t.Fatalf("WEBKIT_DISABLE_DMABUF_RENDERER = %q, want 1", got)
	}
}

func TestPrepareLinuxSessionLeavesDmaBufOnNonNVIDIA(t *testing.T) {
	if err := os.Unsetenv("WEBKIT_DISABLE_DMABUF_RENDERER"); err != nil {
		t.Fatal(err)
	}
	nvidiaPresent = func() bool { return false }
	t.Cleanup(func() { nvidiaPresent = detectNVIDIA })

	PrepareLinuxSession()
	if _, ok := os.LookupEnv("WEBKIT_DISABLE_DMABUF_RENDERER"); ok {
		t.Fatal("WEBKIT_DISABLE_DMABUF_RENDERER was set on a non-NVIDIA host")
	}
}
