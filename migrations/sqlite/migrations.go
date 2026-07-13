package sqlite

import "embed"

//go:embed 001_phase_one.sql
var phaseOneSchema string

//go:embed 002_reconciliation_fields.sql
var reconciliationFields string

func PhaseOneSchema() string {
	return phaseOneSchema
}

type Migration struct {
	Version int
	Name    string
	SQL     string
}

var Migrations = []Migration{
	{Version: 1, Name: "phase_one_schema", SQL: phaseOneSchema},
	{Version: 2, Name: "reconciliation_fields", SQL: reconciliationFields},
}