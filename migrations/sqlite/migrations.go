package sqlite

import _ "embed"

//go:embed 001_phase_one.sql
var phaseOneSchema string

func PhaseOneSchema() string {
	return phaseOneSchema
}
