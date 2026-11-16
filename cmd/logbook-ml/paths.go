package main

import (
	"os"
	"path/filepath"
)

// The training data of the ML track lives in the data/ folder of the
// Logbook-ML repository. This command writes the data the training reads
// there (derived questions, labels, features) and reads the trained
// classifier back from it. LOGBOOK_ML_DATA points at that folder; by default
// it is the Logbook-ML clone next to this repository.
const defaultMLData = "../Logbook-ML/data"

func mlDataDir() string {
	if dir := os.Getenv("LOGBOOK_ML_DATA"); dir != "" {
		return dir
	}
	return defaultMLData
}

// mlData is the default path of a file in the Logbook-ML data folder.
func mlData(name string) string { return filepath.Join(mlDataDir(), name) }

// mlEnvFile is the .env at the root of the Logbook-ML clone (OPENROUTER_API_KEY).
func mlEnvFile() string { return filepath.Join(filepath.Dir(mlDataDir()), ".env") }
