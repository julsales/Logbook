package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"logbook/internal/ml/enem"
	"logbook/internal/ml/enemmodel"
	"logbook/internal/ml/validity"
)

var (
	defaultENEMDir       = mlData("enem")
	defaultENEMModelPath = mlData(enemmodel.FileName)
)

func init() {
	register("enem-model-pack", "pack the classifier trained in Logbook-ML and the ENEM questions into the downloadable ENEM model", runENEMModelPack)
}

func runENEMModelPack(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("enem-model-pack", flag.ContinueOnError)
	dir := fs.String("dir", defaultENEMDir, "folder with the maritaca-ai/enem JSONL files")
	classifierPath := fs.String("classifier", defaultModelPath, "classifier exported by the Logbook-ML training (src/enem/treino.py)")
	out := fs.String("out", defaultENEMModelPath, "ENEM model file to publish")
	if err := fs.Parse(args); err != nil {
		return err
	}
	raw, err := os.ReadFile(*classifierPath)
	if err != nil {
		return fmt.Errorf("read classifier (train it in Logbook-ML first): %w", err)
	}
	classifier, err := validity.LoadClassifier(raw)
	if err != nil {
		return err
	}
	questions, stats, err := enem.ParseDir(*dir)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := enemmodel.Encode(&buf, enemmodel.Bundle{Classifier: &classifier, Questions: questions}); err != nil {
		return err
	}
	if _, err := enemmodel.Decode(bytes.NewReader(buf.Bytes())); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o700); err != nil {
		return err
	}
	if err := os.WriteFile(*out, buf.Bytes(), 0o600); err != nil {
		return err
	}
	sum := sha256.Sum256(buf.Bytes())
	fmt.Fprintf(stdout, "classifier %s, %d questions (skipped: %+v)\n", classifier.ID(), len(questions), stats)
	fmt.Fprintf(stdout, "wrote %s (%d bytes)\nsha256 %s\n", *out, buf.Len(), hex.EncodeToString(sum[:]))
	fmt.Fprintf(stdout, "publish it as %s and set enemmodel.Published.SHA256 to the sha256 above\n", enemmodel.Published.URL)
	return nil
}
