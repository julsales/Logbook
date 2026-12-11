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

//go:embed 003_phase_two.sql
var migration003 string

//go:embed 004_phase_three.sql
var migration004 string

//go:embed 005_phase_four.sql
var migration005 string

//go:embed 006_phase_five.sql
var migration006 string

//go:embed 007_enem_questions.sql
var migration007 string

//go:embed 008_enem_derived_questions.sql
var migration008 string

//go:embed 009_general_chat_summary.sql
var migration009 string

//go:embed 010_chat_summary.sql
var migration010 string

//go:embed 011_general_chat_open_order.sql
var migration011 string

//go:embed 012_notebooks.sql
var migration012 string

//go:embed 013_quiz_artifacts.sql
var migration013 string

//go:embed 014_trash.sql
var migration014 string

//go:embed 015_general_chat_title.sql
var migration015 string

//go:embed 016_review_choice.sql
var migration016 string

//go:embed 017_quiz_question_origin.sql
var migration017 string

//go:embed 018_multiple_note_summaries.sql
var migration018 string

var Migrations = []Migration{
	{Version: 1, SQL: migration001},
	{Version: 2, SQL: migration002},
	{Version: 3, SQL: migration003},
	{Version: 4, SQL: migration004},
	{Version: 5, SQL: migration005},
	{Version: 6, SQL: migration006},
	{Version: 7, SQL: migration007},
	{Version: 8, SQL: migration008},
	{Version: 9, SQL: migration009},
	{Version: 10, SQL: migration010},
	{Version: 11, SQL: migration011},
	{Version: 12, SQL: migration012},
	{Version: 13, SQL: migration013},
	{Version: 14, SQL: migration014},
	{Version: 15, SQL: migration015},
	{Version: 16, SQL: migration016},
	{Version: 17, SQL: migration017},
	{Version: 18, SQL: migration018},
}
