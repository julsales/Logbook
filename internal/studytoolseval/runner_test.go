package studytoolseval

import (
	"context"
	"errors"
	"fmt"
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

type recordedCall struct {
	model     string
	transport Transport
}

type recordingAdapter struct {
	calls []recordedCall
}

func (a *recordingAdapter) ProposeWithToolCalling(_ context.Context, model string, kind studytools.Kind, _ string) (studytools.Candidate, Metrics, error) {
	a.calls = append(a.calls, recordedCall{model: model, transport: TransportToolCalling})
	return validCandidate(kind), Metrics{}, nil
}

func (a *recordingAdapter) ProposeWithStructuredOutput(_ context.Context, model string, kind studytools.Kind, _ string) (studytools.Candidate, Metrics, error) {
	a.calls = append(a.calls, recordedCall{model: model, transport: TransportStructured})
	return validCandidate(kind), Metrics{}, nil
}

func TestEvaluateDiscardsOneWarmupPerInstalledModel(t *testing.T) {
	adapter := &recordingAdapter{}
	report := Evaluate(context.Background(), adapter, Discovery{Installed: []string{"model-a", "model-b"}}, 1, 0)

	if len(report.Results) != 8 { // 2 models x 2 fixtures x 2 transports x 1 repetition
		t.Fatalf("results = %d, want 8 measured results", len(report.Results))
	}
	if len(adapter.calls) != 10 {
		t.Fatalf("adapter calls = %d, want 10 including one discarded warm-up per model", len(adapter.calls))
	}
	firstCall := map[string]int{}
	counts := map[string]int{}
	for i, call := range adapter.calls {
		if _, ok := firstCall[call.model]; !ok {
			firstCall[call.model] = i
		}
		counts[call.model]++
	}
	if firstCall["model-a"] != 0 || firstCall["model-b"] != 5 {
		t.Fatalf("first calls = %v, want one warm-up before each model's 4 measured calls", firstCall)
	}
	if adapter.calls[0].transport != TransportStructured || adapter.calls[5].transport != TransportStructured {
		t.Fatalf("warm-up transports = %q, %q; want structured output", adapter.calls[0].transport, adapter.calls[5].transport)
	}
	for model, count := range counts {
		if count != 5 {
			t.Fatalf("calls for %s = %d, want 5 including warm-up", model, count)
		}
	}
}

func TestEvaluateAlternatesTransportOrderAcrossFixtureRepetitions(t *testing.T) {
	adapter := &recordingAdapter{}
	Evaluate(context.Background(), adapter, Discovery{Installed: []string{"model-a"}}, 2, 0)

	measured := adapter.calls[1:] // discard the one model warm-up
	want := []Transport{
		TransportToolCalling, TransportStructured,
		TransportStructured, TransportToolCalling,
		TransportToolCalling, TransportStructured,
		TransportStructured, TransportToolCalling,
	}
	if len(measured) != len(want) {
		t.Fatalf("measured calls = %d, want %d", len(measured), len(want))
	}
	for i, call := range measured {
		if call.transport != want[i] {
			t.Errorf("measured call %d transport = %q, want %q", i, call.transport, want[i])
		}
	}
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
		{err: fmt.Errorf("%w: %w", ai.ErrStudyToolInvalidResponse, studytools.ErrInvalidItemCount), want: "domain_invalid"},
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
	report, err := run(t.Context(), Config{Host: server.URL, HTTPClient: server.Client(), Repetitions: 1}, ai.Hardware{VRAMGB: 8, RAMGB: 16})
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
