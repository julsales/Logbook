package enemmodel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"logbook/internal/ml/enem"
	"logbook/internal/ml/validity"
)

func sampleBundle() Bundle {
	return Bundle{
		Classifier: &validity.Classifier{
			Family: "decision_tree", Params: "depth=1", Threshold: 0.5, FeatureNames: validity.FeatureNames,
			Tree: &validity.Tree{Root: &validity.TreeNode{Feature: 1, Threshold: 0.5, Left: &validity.TreeNode{Proba: 0.9}, Right: &validity.TreeNode{Proba: 0.1}}},
		},
		Questions: []enem.Question{{ID: "2023-100", Year: 2023, Number: 100, Area: enem.AreaNatureza, Stem: "Qual processo libera O2?", Alternatives: []string{"Fotossíntese", "Respiração", "Fermentação", "Digestão", "Osmose"}, AnswerKey: "A"}},
	}
}

func encoded(t *testing.T, b Bundle) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := Encode(&buf, b); err != nil {
		t.Fatalf("Encode() error = %v", err)
	}
	return buf.Bytes()
}

func checksum(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func TestEncodeDecodeKeepsClassifierAndQuestions(t *testing.T) {
	got, err := Decode(bytes.NewReader(encoded(t, sampleBundle())))
	if err != nil {
		t.Fatalf("Decode() error = %v", err)
	}
	if got.Format != Format || got.Classifier == nil || got.Classifier.ID() != "decision_tree depth=1" || len(got.Questions) != 1 {
		t.Fatalf("bundle = %+v", got)
	}
}

func TestDecodeRejectsAClassifierFromAnotherFeatureSet(t *testing.T) {
	b := sampleBundle()
	b.Classifier.FeatureNames = []string{"other"}
	if _, err := Decode(bytes.NewReader(encoded(t, b))); err == nil {
		t.Fatal("Decode() error = nil, want a feature mismatch")
	}
}

func TestDecodeKeepsAModelThatUsesLexicalFeaturesAndBoosting(t *testing.T) {
	b := sampleBundle()
	names := append(append([]string{}, validity.FeatureNames...), validity.LexicalNames...)
	b.Classifier = &validity.Classifier{
		Family: "lightgbm", Params: "n_estimators=100", Threshold: 0.4, FeatureNames: names,
		Boosting: &validity.Boosting{Bias: -1, Trees: []*validity.BoostNode{
			{Feature: len(validity.FeatureNames) + 4, Threshold: 0.5, Left: &validity.BoostNode{Value: -0.2}, Right: &validity.BoostNode{Value: 1.5}},
		}},
	}
	got, err := Decode(bytes.NewReader(encoded(t, b)))
	if err != nil {
		t.Fatalf("Decode() error = %v; a model with the lexical features and boosting must load", err)
	}
	if !got.Classifier.NeedsLexical() || got.Classifier.ID() != "lightgbm n_estimators=100" {
		t.Fatalf("classifier = %+v", got.Classifier)
	}
}

func TestDecodeNeedsQuestions(t *testing.T) {
	b := sampleBundle()
	b.Questions = nil
	if _, err := Decode(bytes.NewReader(encoded(t, b))); err == nil {
		t.Fatal("Decode() error = nil, want a model without questions refused")
	}
}

func TestDownloadVerifiesTheChecksumBeforeInstalling(t *testing.T) {
	data := encoded(t, sampleBundle())
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write(data) }))
	defer server.Close()
	store := Store{Path: filepath.Join(t.TempDir(), "ml", FileName)}

	bad := Release{URL: server.URL, SHA256: strings.Repeat("0", 64)}
	if err := store.Download(context.Background(), server.Client(), bad); err == nil {
		t.Fatal("Download() error = nil, want checksum mismatch")
	}
	if store.Installed() {
		t.Fatal("a model with a wrong checksum was installed")
	}

	good := Release{URL: server.URL, SHA256: checksum(data)}
	if err := store.Download(context.Background(), server.Client(), good); err != nil {
		t.Fatalf("Download() error = %v", err)
	}
	if !store.Installed() {
		t.Fatal("model not installed after a verified download")
	}
	bundle, err := store.Load()
	if err != nil || len(bundle.Questions) != 1 {
		t.Fatalf("Load() = %+v, %v", bundle, err)
	}
	leftovers, _ := filepath.Glob(filepath.Join(filepath.Dir(store.Path), "*.part"))
	if len(leftovers) != 0 {
		t.Fatalf("partial files left: %v", leftovers)
	}
}

func TestUnpublishedReleaseCannotBeDownloaded(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), FileName)}
	if err := store.Download(context.Background(), nil, Release{}); err != ErrNotPublished {
		t.Fatalf("Download() error = %v, want ErrNotPublished", err)
	}
}

func TestRemoveUninstalls(t *testing.T) {
	store := Store{Path: filepath.Join(t.TempDir(), FileName)}
	if err := os.WriteFile(store.Path, encoded(t, sampleBundle()), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := store.Remove(); err != nil || store.Installed() {
		t.Fatalf("Remove() = %v, installed = %v", err, store.Installed())
	}
}

func TestPublishedModelComesFromHuggingFace(t *testing.T) {
	got := HuggingFace("someone/enem", "v2", strings.Repeat("a", 64))
	if got.URL != "https://huggingface.co/someone/enem/resolve/v2/enem-model.json.gz" || !got.Available() {
		t.Fatalf("HuggingFace() = %+v", got)
	}
	if !strings.HasPrefix(Published.URL, "https://huggingface.co/"+HFRepo+"/resolve/"+HFRevision+"/") {
		t.Fatalf("Published.URL = %q, want the Hugging Face repo %s", Published.URL, HFRepo)
	}
}

func TestDecodeKeepsTheJudgeBlockAndRefusesAnotherPrompt(t *testing.T) {
	for _, c := range []struct {
		prompt string
		ok     bool
	}{{"80bc54e98576", true}, {"000000000000", false}} {
		b := sampleBundle()
		b.Classifier.FeatureNames = []string{"cos_question_stem", "juiz_chave_correta"}
		b.Classifier.Judge = &validity.JudgeSpec{Name: "llama-3.1-8b", Ollama: "llama3.1:8b", Prompt: c.prompt}
		var buf bytes.Buffer
		if err := Encode(&buf, b); err != nil {
			t.Fatal(err)
		}
		got, err := Decode(&buf)
		if c.ok && (err != nil || got.Classifier.Judge == nil || got.Classifier.Judge.Ollama != "llama3.1:8b") {
			t.Fatalf("Decode() = %+v, %v", got.Classifier, err)
		}
		if !c.ok && err == nil {
			t.Fatal("a model trained with another judge prompt was accepted")
		}
	}
}

func TestDecodeKeepsOneClassifierPerJudge(t *testing.T) {
	judged := func(model string) *validity.Classifier {
		c := *sampleBundle().Classifier
		c.FeatureNames = []string{"cos_question_stem", "juiz_chave_correta"}
		c.Judge = &validity.JudgeSpec{Ollama: model, Prompt: "80bc54e98576"}
		if model == "qwen3:4b" {
			reasoning := true
			c.Judge.Reasoning = &reasoning
		}
		return &c
	}
	b := sampleBundle()
	b.Classifier = judged("llama3.1:8b")
	b.JudgeClassifiers = []*validity.Classifier{judged("qwen3:4b")}
	got, err := Decode(bytes.NewReader(encoded(t, b)))
	if err != nil || len(got.Classifiers()) != 2 || got.Classifiers()[1].Judge.Ollama != "qwen3:4b" {
		t.Fatalf("Decode() = %+v, %v", got, err)
	}
	b.JudgeClassifiers = []*validity.Classifier{judged("llama3.1:8b")}
	if _, err := Decode(bytes.NewReader(encoded(t, b))); err == nil {
		t.Fatal("two classifiers for one judge accepted")
	}
	b.JudgeClassifiers = []*validity.Classifier{sampleBundle().Classifier}
	if _, err := Decode(bytes.NewReader(encoded(t, b))); err == nil {
		t.Fatal("an extra classifier without a judge accepted")
	}
}
