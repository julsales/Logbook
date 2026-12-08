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
	var judgePaths []string
	fs.Func("judge-classifier", "classifier fitted on another judge than -classifier's (repeat, in order of preference)", func(path string) error {
		judgePaths = append(judgePaths, path)
		return nil
	})
	if err := fs.Parse(args); err != nil {
		return err
	}
	classifier, err := readClassifier(*classifierPath)
	if err != nil {
		return err
	}
	var judged []*validity.Classifier
	for _, path := range judgePaths {
		extra, err := readClassifier(path)
		if err != nil {
			return err
		}
		judged = append(judged, &extra)
	}
	questions, stats, err := enem.ParseDir(*dir)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := enemmodel.Encode(&buf, enemmodel.Bundle{Classifier: &classifier, JudgeClassifiers: judged, Questions: questions}); err != nil {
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

func readClassifier(path string) (validity.Classifier, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return validity.Classifier{}, fmt.Errorf("read classifier (train it in Logbook-ML first): %w", err)
	}
	return validity.LoadClassifier(raw)
}
