# Feature Contract — Distribution

- Linux user-facing distribution is a versioned AppImage.
- Windows user-facing distribution is a Wails NSIS installer.
- Pull requests build/smoke packaging artifacts as quality gates.
- Ordinary merges/pushes to `main` are not user-facing releases.
- Version tags publish stable/prerelease GitHub Releases with versioned artifacts and checksums according to the release workflow.

See `../technical/packaging.md` for implementation constraints.
