package main

import (
	"bufio"
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"logbook/internal/ml/rageval"
)

func decodeEvalJSON(data []byte, value any) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(value); err != nil {
		return errors.New("invalid evaluation JSON")
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		return errors.New("evaluation JSON contains trailing data")
	}
	return nil
}
func readEvalJSON(path string, value any) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return decodeEvalJSON(raw, value)
}
func readEvalJSONL[T any](path string) ([]T, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	scanner := bufio.NewScanner(file)
	scanner.Buffer(make([]byte, 64*1024), 2*1024*1024)
	var rows []T
	for scanner.Scan() {
		if strings.TrimSpace(scanner.Text()) == "" {
			continue
		}
		var row T
		if err := decodeEvalJSON(scanner.Bytes(), &row); err != nil {
			return nil, fmt.Errorf("invalid evaluation record at row %d", len(rows)+1)
		}
		rows = append(rows, row)
	}
	return rows, scanner.Err()
}
func newEvalDirectory(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	if err := os.Mkdir(path, 0o700); err != nil {
		return errors.New("output directory must be new; previous evidence is never overwritten")
	}
	return nil
}
func writeEvalFile(path string, write func(io.Writer) error) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	writeErr := write(file)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	return closeErr
}
func writeEvalJSON(path string, value any) error {
	return writeEvalFile(path, func(w io.Writer) error {
		encoder := json.NewEncoder(w)
		encoder.SetIndent("", "  ")
		return encoder.Encode(value)
	})
}
func writeEvalJSONL[T any](path string, rows []T) error {
	return writeEvalFile(path, func(w io.Writer) error {
		encoder := json.NewEncoder(w)
		for _, row := range rows {
			if err := encoder.Encode(row); err != nil {
				return err
			}
		}
		return nil
	})
}

var judgmentColumns = []string{"run_id", "answer_id", "rater", "kind", "source_id", "sentence", "faithful", "relevance", "supported", "source_excerpt"}

func writeJudgmentCSV(path string, sheet []rageval.Judgment) error {
	return writeEvalFile(path, func(w io.Writer) error {
		csvWriter := csv.NewWriter(w)
		if err := csvWriter.Write(judgmentColumns); err != nil {
			return err
		}
		for _, j := range sheet {
			faithful, relevance := "", ""
			if j.Faithful != nil {
				faithful = strconv.FormatBool(*j.Faithful)
			}
			if j.Relevance != nil {
				relevance = strconv.Itoa(*j.Relevance)
			}
			if err := csvWriter.Write([]string{j.RunID, j.AnswerID, j.Rater, "answer", "", "", faithful, relevance, "", ""}); err != nil {
				return err
			}
			for _, c := range j.Citations {
				support := ""
				if c.Supported != nil {
					support = strconv.FormatBool(*c.Supported)
				}
				if err := csvWriter.Write([]string{j.RunID, j.AnswerID, j.Rater, "citation", c.SourceID, c.Sentence, "", "", support, c.Evidence}); err != nil {
					return err
				}
			}
		}
		csvWriter.Flush()
		return csvWriter.Error()
	})
}
