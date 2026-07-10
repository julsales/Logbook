//go:build !cgo

package workspace

import _ "modernc.org/sqlite"

const sqliteDriverName = "sqlite"
