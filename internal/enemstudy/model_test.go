package enemstudy

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/Logbook-Team/Logbook-ML/src/ml/derived"
	"github.com/Logbook-Team/Logbook-ML/src/ml/enem"
	"github.com/Logbook-Team/Logbook-ML/src/ml/enemmodel"
	"github.com/Logbook-Team/Logbook-ML/src/ml/validity"
)

// fakeModel stands in for *enemmodel.Store.
type fakeModel struct {
	installed   bool
	bundle      enemmodel.Bundle
	downloadErr error
	downloads   int
	release     enemmodel.Release
}

func (m *fakeModel) Installed() bool { return m.installed }
func (m *fakeModel) Load() (enemmodel.Bundle, error) {
	if !m.installed {
		return enemmodel.Bundle{}, errors.New("not installed")
	}
	return m.bundle, nil
}
func (m *fakeModel) Download(_ context.Context, _ *http.Client, release enemmodel.Release) error {
	m.downloads++
	m.release = release
	if m.downloadErr != nil {
		return m.downloadErr
	}
	m.installed = true
	return nil
}
func (m *fakeModel) Remove() error { m.installed = false; return nil }

func modelBundle(classifier *validity.Classifier) enemmodel.Bundle {
	if classifier == nil {
		classifier = answerKeyClassifier()
	}
	return enemmodel.Bundle{Format: enemmodel.Format, Classifier: classifier, Questions: []enem.Question{baseQuestion}}
}

var publishedRelease = enemmodel.Release{URL: "https://example.test/enem-model.json.gz", SHA256: "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"}

// countingDataset records what the model download stores in the workspace.
type countingDataset struct {
	fakeDataset
	stored   *int
	embedded *int
}

func (d countingDataset) ImportQuestions(q []enem.Question) (int, error) {
	*d.stored += len(q)
	return len(q), nil
}
func (d countingDataset) EmbedMissing(context.Context) (int, error) { *d.embedded++; return 0, nil }
func (d countingDataset) Counts() ([]enem.AreaCount, error) {
	return []enem.AreaCount{{Year: 2023, Area: enem.AreaNatureza, Count: *d.stored}}, nil
}

func newModelService(model *fakeModel, release enemmodel.Release) (*Service, *fakeJobs, *int, *int, *[]string) {
	stored, embedded := 0, 0
	var events []string
	jobs := &fakeJobs{}
	service := NewService(nil, nil, countingDataset{stored: &stored, embedded: &embedded}, derived.Generator{}, nil, nil, nil, nil)
	service.SetJobStarter(jobs)
	service.SetModel(model, release)
	service.SetEmit(func(event string, _ any) { events = append(events, event) })
	return service, jobs, &stored, &embedded, &events
}

func TestModelDownloadInstallsAndStoresItsQuestions(t *testing.T) {
	model := &fakeModel{bundle: modelBundle(nil)}
	service, jobs, stored, embedded, events := newModelService(model, publishedRelease)

	before, _ := service.ModelStatus()
	if !before.Published || before.Installed {
		t.Fatalf("status before = %+v, want published and not installed", before)
	}
	if _, err := service.StartModelDownload(); err != nil {
		t.Fatalf("StartModelDownload() error = %v", err)
	}
	if err := jobs.wait(t); err != nil {
		t.Fatalf("download job error = %v", err)
	}
	if model.release != publishedRelease || *stored != 1 || *embedded != 1 {
		t.Fatalf("release %+v, stored %d, embedded %d", model.release, *stored, *embedded)
	}
	after, _ := service.ModelStatus()
	if !after.Installed || after.Questions != 1 || after.Classifier != "decision_tree test" {
		t.Fatalf("status after = %+v", after)
	}
	if len(*events) != 1 || (*events)[0] != EventModelInstalled {
		t.Fatalf("events = %v, want model installed", *events)
	}
}

func TestUnpublishedModelCannotBeDownloaded(t *testing.T) {
	model := &fakeModel{}
	service, _, _, _, _ := newModelService(model, enemmodel.Release{})
	if _, err := service.StartModelDownload(); !errors.Is(err, enemmodel.ErrNotPublished) {
		t.Fatalf("StartModelDownload() error = %v, want ErrNotPublished", err)
	}
	if model.downloads != 0 {
		t.Fatal("an unpublished model was downloaded")
	}
}

func TestFailedModelDownloadStoresNothing(t *testing.T) {
	model := &fakeModel{downloadErr: errors.New("offline")}
	service, jobs, stored, _, events := newModelService(model, publishedRelease)
	if _, err := service.StartModelDownload(); err != nil {
		t.Fatalf("StartModelDownload() error = %v", err)
	}
	if err := jobs.wait(t); err == nil {
		t.Fatal("download job error = nil, want the failure")
	}
	if *stored != 0 || len(*events) != 0 {
		t.Fatalf("stored %d questions and emitted %v after a failed download", *stored, *events)
	}
}

func TestGenerationNeedsTheModel(t *testing.T) {
	h := newHarness(t, validReply, nil)
	h.service.SetModel(&fakeModel{}, publishedRelease)
	if _, err := h.service.StartGeneration(h.noteID, "qwen3:1.7b"); !errors.Is(err, ErrNoModel) {
		t.Fatalf("StartGeneration() error = %v, want ErrNoModel", err)
	}
}

func TestRemovingTheModelHidesIt(t *testing.T) {
	model := &fakeModel{installed: true, bundle: modelBundle(nil)}
	service, _, _, _, events := newModelService(model, publishedRelease)
	if err := service.RemoveModel(); err != nil {
		t.Fatalf("RemoveModel() error = %v", err)
	}
	status, _ := service.ModelStatus()
	if status.Installed || len(*events) != 1 {
		t.Fatalf("status = %+v, events = %v", status, *events)
	}
}
