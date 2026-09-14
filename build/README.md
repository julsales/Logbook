# Build Directory

The build directory is used to house all the build files and assets for your application.

The structure is:

* bin - Output directory
* linux - AppImage desktop entry, AppStream metadata, and AppRun hooks
* darwin - macOS specific files
* windows - Windows specific files

## Linux

The `linux` directory holds the files used to wrap `build/bin/logbook` as
an AppImage (see `scripts/package-linux-appimage.sh`). Pull-request CI smokes
`Logbook-x86_64.AppImage`; GitHub Releases attach `Logbook-<version>-x86_64.AppImage`.

- `logbook.desktop` — freedesktop entry. `StartupWMClass=logbook` matches GTK's
  program name so KDE Plasma groups the window and shows the right icon.
- `io.github.julsales.logbook.metainfo.xml` — AppStream metadata. Names KDE
  Plasma as the primary desktop and documents xdg-desktop-portal file dialogs.
- `apprun-hooks/logbook-desktop.sh` — sourced by AppRun: `GTK_USE_PORTAL=1`,
  `WEBKIT_EXEC_PATH` for bundled WebKit helpers, NVIDIA dma-buf workaround.
  Does not force `GDK_BACKEND=x11`.

Generated trees (`AppDir/`, `.tool-cache/`) are gitignored.

## Mac

The `darwin` directory holds files specific to Mac builds.
These may be customised and used as part of the build. To return these files to the default state, simply delete them
and
build with `wails build`.

The directory contains the following files:

- `Info.plist` - the main plist file used for Mac builds. It is used when building using `wails build`.
- `Info.dev.plist` - same as the main plist file but used when building using `wails dev`.

## Windows

The `windows` directory contains the manifest and rc files used when building with `wails build`.
These may be customised for your application. To return these files to the default state, simply delete them and
build with `wails build`.

- `icon.ico` - The icon used for the application. This is used when building using `wails build`. If you wish to
  use a different icon, simply replace this file with your own. If it is missing, a new `icon.ico` file
  will be created using the `appicon.png` file in the build directory.
- `installer/*` - The files used to create the Windows installer. These are used when building using `wails build`.
- `info.json` - Application details used for Windows builds. The data here will be used by the Windows installer,
  as well as the application itself (right click the exe -> properties -> details)
- `wails.exe.manifest` - The main application manifest file.
