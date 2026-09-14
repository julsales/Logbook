package integration_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLinuxPackagingManifestsTargetKDE(t *testing.T) {
	root := findModuleRoot(t)
	desktop := readRepoFile(t, root, "build/linux/logbook.desktop")
	hook := readRepoFile(t, root, "build/linux/apprun-hooks/logbook-desktop.sh")
	metainfo := readRepoFile(t, root, "build/linux/io.github.julsales.logbook.metainfo.xml")

	for _, want := range []string{
		"Name=Logbook",
		"Exec=logbook",
		"StartupWMClass=logbook",
		"X-KDE-StartupNotify=true",
		"Categories=Office;Education;",
	} {
		if !strings.Contains(desktop, want) {
			t.Errorf("logbook.desktop missing %q", want)
		}
	}
	for _, want := range []string{
		"GTK_USE_PORTAL=1",
		"LD_LIBRARY_PATH",
		"WEBKIT_EXEC_PATH",
		"WEBKIT_DISABLE_DMABUF_RENDERER",
		"Do not force GDK_BACKEND=x11",
	} {
		if !strings.Contains(hook, want) {
			t.Errorf("logbook-desktop.sh missing %q", want)
		}
	}
	for _, want := range []string{
		"io.github.julsales.logbook",
		"KDE Plasma",
		"xdg-desktop-portal",
		"logbook.desktop",
	} {
		if !strings.Contains(metainfo, want) {
			t.Errorf("metainfo missing %q", want)
		}
	}
}

func TestLinuxPackagingScriptsExist(t *testing.T) {
	root := findModuleRoot(t)
	for _, rel := range []string{
		"scripts/package-linux-appimage.sh",
		"scripts/smoke-linux-appimage.sh",
		"scripts/check-linux-packaging-sources.sh",
		"scripts/check-linux-glibc.sh",
		"scripts/check-linux-appimage-distro.sh",
	} {
		body := strings.TrimSpace(readRepoFile(t, root, rel))
		if !strings.HasPrefix(body, "#!/usr/bin/env bash") {
			t.Errorf("%s must start with a bash shebang", rel)
		}
	}
}

func TestLinuxPackagingPinsGtkPlugin(t *testing.T) {
	root := findModuleRoot(t)
	body := readRepoFile(t, root, "scripts/package-linux-appimage.sh")
	if strings.Contains(body, "linuxdeploy-plugin-gtk/master/") {
		t.Fatal("gtk plugin URL must be a commit SHA, not master")
	}
	if !strings.Contains(body, "LINUXDEPLOY_GTK_SHA256=") {
		t.Fatal("gtk plugin download must verify a pinned SHA-256")
	}
}
	root := findModuleRoot(t)
	for _, rel := range []string{
		"scripts/package-linux-appimage.sh",
		"scripts/smoke-linux-appimage.sh",
		"scripts/check-linux-packaging-sources.sh",
		"scripts/check-linux-glibc.sh",
		"scripts/check-linux-appimage-distro.sh",
	} {
		body := strings.TrimSpace(readRepoFile(t, root, rel))
		if !strings.HasPrefix(body, "#!/usr/bin/env bash") {
			t.Errorf("%s must start with a bash shebang", rel)
		}
	}
}

func findModuleRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("go.mod not found")
		}
		dir = parent
	}
}

func readRepoFile(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
