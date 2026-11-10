package enemstudy

import (
	"context"
	"errors"
	"testing"

	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

type recordingDownloader struct {
	dir string
	err error
}

func (d *recordingDownloader) Download(_ context.Context, dir string, progress func(int, int)) error {
	d.dir = dir
	if progress != nil {
		progress(1, 1)
	}
	return d.err
}

type recordingDataset struct {
	fakeDataset
	imported *string
}

func (d recordingDataset) ImportDir(dir string) (enem.ImportResult, error) {
	*d.imported = dir
	return enem.ImportResult{Questions: 393}, nil
}

func TestDownloadPackImportsWhatItDownloaded(t *testing.T) {
	jobs := &fakeJobs{}
	var imported string
	var events []string
	service := NewService(nil, nil, recordingDataset{imported: &imported}, derived.Generator{}, nil, nil, nil, nil)
	service.SetJobStarter(jobs)
	service.SetEmit(func(event string, _ any) { events = append(events, event) })
	downloader := &recordingDownloader{}

	if _, err := service.StartDownload(downloader, "/data/ml/enem"); err != nil {
		t.Fatalf("StartDownload() error = %v", err)
	}
	if err := jobs.wait(t); err != nil {
		t.Fatalf("download job error = %v", err)
	}
	if downloader.dir != "/data/ml/enem" || imported != "/data/ml/enem" {
		t.Fatalf("downloaded to %q and imported %q, want both in the pack folder", downloader.dir, imported)
	}
	if len(events) != 1 || events[0] != EventImportDone {
		t.Fatalf("events = %v, want the import done event", events)
	}
}

func TestDownloadPackFailureImportsNothing(t *testing.T) {
	jobs := &fakeJobs{}
	var imported string
	service := NewService(nil, nil, recordingDataset{imported: &imported}, derived.Generator{}, nil, nil, nil, nil)
	service.SetJobStarter(jobs)

	if _, err := service.StartDownload(&recordingDownloader{err: errors.New("offline")}, "/data/ml/enem"); err != nil {
		t.Fatalf("StartDownload() error = %v", err)
	}
	if err := jobs.wait(t); err == nil {
		t.Fatal("download job error = nil, want the download failure")
	}
	if imported != "" {
		t.Fatalf("imported %q after a failed download", imported)
	}
}

func TestDownloadPackNeedsAFolder(t *testing.T) {
	service := NewService(nil, nil, fakeDataset{}, derived.Generator{}, nil, nil, nil, nil)
	service.SetJobStarter(&fakeJobs{})
	if _, err := service.StartDownload(&recordingDownloader{}, " "); err == nil {
		t.Fatal("StartDownload() error = nil, want a missing folder error")
	}
}
