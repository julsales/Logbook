package sqlite

import _ "embed"

type Migration struct {
	Version int
	SQL     string
}

//go:embed 001_phase_one.sql
var migration001 string

//go:embed 002_reconciliation_fields.sql
var migration002 string

var Migrations = []Migration{
	{Version: 1, SQL: migration001},
	{Version: 2, SQL: migration002},
}
