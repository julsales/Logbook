# Wails local build cleanliness — 2026-09-15

Local Wails builds were leaving six generated binding/runtime files and `go.mod` modified even when no API or dependency changed. The build and install commands now skip automatic binding generation and Go module syncing. Bindings remain committed and are regenerated explicitly after exported Wails methods change.
