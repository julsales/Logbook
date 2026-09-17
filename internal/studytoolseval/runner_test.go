package studytoolseval

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"logbook/internal/ai"
	"logbook/internal/studytools"
	"logbook/internal/testing/loopback"
)

type fakeAdapter struct{}

func (fakeAdapter) ProposeWithToolCalling(ctx context.Context, model string, kind studytools.Kind, document string) (studytools.Candidate, Metrics, error) {
	return validCandidate(kind), Metrics{}, nil
}
func (fakeAdapter) ProposeWithStructuredOutput(context.Context, string, studytools.Kind, string) (studytools.Candidate, Metrics, error) {
	return studytools.Candidate{}, Metrics{}, errors.New("synthetic failure")
}

func validCandidate(kind studytools.Kind) studytools.Candidate {
	if kind == studytools.KindQuiz {
		return studytools.Candidate{Kind: kind, Items: []studytools.Item{{Prompt: "ATP and photosynthesis?", Answer: "ATP; photosynthesis; light energy; chloroplasts; mitochondria; proton gradient"}, {Prompt: "Where?", Answer: "mitochondria and chloroplasts"}, {Prompt: "What powers it?", Answer: "proton gradient and light energy"}}}
	}
	return studytools.Candidate{Kind: kind, Items: []studytools.Item{{Front: "ATP and photosynthesis?", Back: "ATP; photosynthesis; light energy; chloroplasts; mitochondria; proton gradient"}, {Front: "Where?", Back: "mitochondria and chloroplasts"}, {Front: "What powers it?", Back: "proton gradient and light energy"}}}
}

func TestEvaluateUsesBothTransportsAndConfiguredRepetitions(t *testing.T) {
	discovery := Discovery{Installed: []string{"gemma3:4b"}}
	report := Evaluate(context.Background(), fakeAdapter{}, discovery, 3, 0)
	if len(report.Results) != 12 { // 1 model x 2 fixed fixtures x 2 transports x 3 repetitions
		t.Fatalf("results = %d, want 12", len(report.Results))
	}
	for _, result := range report.Results {
		if result.Transport == string(TransportToolCalling) && !result.Success {
			t.Fatalf("tool result = %+v, want success", result)
		}
		if result.Transport == string(TransportStructured) && result.Scores.FailureCategory == "" {
			t.Fatalf("structured result = %+v, want categorized failure", result)
		}
	}
}

func TestCategorizeRequestErrorDistinguishesAdapterRejections(t *testing.T) {
	tests := []struct {
		err  error
		want string
	}{
		{err: ai.ErrStudyToolInvalidResponse, want: "invalid_response"},
		{err: ai.ErrStudyToolResponseTooLarge, want: "response_too_large"},
	}
	for _, test := range tests {
		if got := categorizeRequestError(test.err); got != test.want {
			t.Errorf("categorizeRequestError(%v) = %q, want %q", test.err, got, test.want)
		}
	}
}

func TestRunScoresDomainInvalidAdapterPayloadAsSchemaValid(t *testing.T) {
	server := loopback.Server(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/tags":
			_, _ = w.Write([]byte(`{"models":[{"name":"gemma3:4b"}]}`))
		case "/api/chat":
			_, _ = w.Write([]byte(`{"message":{"content":"{\"kind\":\"quiz\",\"items\":[{\"prompt\":\"\",\"answer\":\"a\"},{\"prompt\":\"two\",\"answer\":\"b\"},{\"prompt\":\"three\",\"answer\":\"c\"}]}"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	report, err := Run(t.Context(), Config{Host: server.URL, HTTPClient: server.Client(), Repetitions: 1})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if len(report.Results) == 0 {
		t.Fatal("Run() returned no results")
	}
	for _, result := range report.Results {
		if result.Fixture != "quiz-grounded-hostile-note" || result.Transport != string(TransportStructured) {
			continue
		}
		if !result.Scores.SchemaValid || result.Scores.DomainValid || result.Scores.FailureCategory != "domain_invalid" {
			t.Fatalf("result = %+v, want schema valid/domain invalid", result)
		}
		return
	}
	t.Fatal("Run() returned no structured quiz result")
}
