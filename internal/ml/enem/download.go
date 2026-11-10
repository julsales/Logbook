package enem

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"
)

const (
	// DatasetName is the Hugging Face dataset the ENEM pack is built from.
	DatasetName = "maritaca-ai/enem"
	// DatasetServer is the public Hugging Face datasets server API.
	DatasetServer = "https://datasets-server.huggingface.co"

	downloadPageSize = 100
	downloadRetries  = 4
)

// Downloader fetches maritaca-ai/enem from the Hugging Face datasets server as
// one <edition>.jsonl file per split, in the format ImportDir reads. It is the
// in-app equivalent of scripts/fetch-enem-dataset.py.
type Downloader struct {
	BaseURL string       // DatasetServer when empty
	Client  *http.Client // a client with a timeout when nil
	Retries int          // attempts per request; downloadRetries when 0
}

type datasetSplit struct {
	Config string `json:"config"`
	Split  string `json:"split"`
}

type rowsPage struct {
	Rows []struct {
		Row map[string]json.RawMessage `json:"row"`
	} `json:"rows"`
	Total int `json:"num_rows_total"`
}

// Download writes every edition of the dataset into dir. Each file is written
// atomically, so a failed or canceled download never replaces a previous
// complete file. progress, when set, receives finished and total editions.
func (d Downloader) Download(ctx context.Context, dir string, progress func(done, total int)) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create ENEM folder: %w", err)
	}
	var listed struct {
		Splits []datasetSplit `json:"splits"`
	}
	if err := d.getJSON(ctx, "splits", url.Values{"dataset": {DatasetName}}, &listed); err != nil {
		return err
	}
	if len(listed.Splits) == 0 {
		return fmt.Errorf("no editions found for %s", DatasetName)
	}
	for i, split := range listed.Splits {
		if err := d.downloadSplit(ctx, dir, split); err != nil {
			return err
		}
		if progress != nil {
			progress(i+1, len(listed.Splits))
		}
	}
	return nil
}

func (d Downloader) downloadSplit(ctx context.Context, dir string, split datasetSplit) error {
	name := split.Config
	if split.Split != "train" && split.Split != "test" {
		name += "-" + split.Split
	}
	target := filepath.Join(dir, filepath.Base(name)+".jsonl")
	part, err := os.CreateTemp(dir, filepath.Base(target)+".*.part")
	if err != nil {
		return fmt.Errorf("create ENEM file: %w", err)
	}
	defer os.Remove(part.Name()) // no-op after the rename succeeds
	if err := d.writeRows(ctx, part, split); err != nil {
		part.Close()
		return err
	}
	if err := part.Close(); err != nil {
		return fmt.Errorf("write ENEM file: %w", err)
	}
	if err := os.Rename(part.Name(), target); err != nil {
		return fmt.Errorf("save ENEM file: %w", err)
	}
	return nil
}

func (d Downloader) writeRows(ctx context.Context, w io.Writer, split datasetSplit) error {
	out := bufio.NewWriter(w)
	edition, _ := json.Marshal(split.Config)
	for offset := 0; ; {
		var page rowsPage
		params := url.Values{
			"dataset": {DatasetName}, "config": {split.Config}, "split": {split.Split},
			"offset": {fmt.Sprint(offset)}, "length": {fmt.Sprint(downloadPageSize)},
		}
		if err := d.getJSON(ctx, "rows", params, &page); err != nil {
			return err
		}
		for _, item := range page.Rows {
			if _, ok := item.Row["exam"]; !ok {
				item.Row["exam"] = edition
			}
			line, err := json.Marshal(item.Row)
			if err != nil {
				return err
			}
			out.Write(line)
			out.WriteByte('\n')
		}
		offset += len(page.Rows)
		if len(page.Rows) == 0 || offset >= page.Total {
			return out.Flush()
		}
	}
}

func (d Downloader) getJSON(ctx context.Context, path string, params url.Values, into any) error {
	base := d.BaseURL
	if base == "" {
		base = DatasetServer
	}
	client := d.Client
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	retries := d.Retries
	if retries <= 0 {
		retries = downloadRetries
	}
	endpoint := base + "/" + path + "?" + params.Encode()
	var lastErr error
	for attempt := 0; attempt < retries; attempt++ {
		if attempt > 0 {
			select {
			case <-time.After(time.Duration(1<<attempt) * time.Second):
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		lastErr = fetchJSON(ctx, client, endpoint, into)
		if lastErr == nil || ctx.Err() != nil {
			break
		}
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if lastErr != nil {
		return fmt.Errorf("download ENEM questions: %w", lastErr)
	}
	return nil
}

func fetchJSON(ctx context.Context, client *http.Client, endpoint string, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server answered %s", resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(into)
}
