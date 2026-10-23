package studytoolseval

import (
	"context"
	"errors"
	"net/url"
	"strings"
	"time"

	"logbook/internal/ai"
	"logbook/internal/studytools"
)

const defaultRequestTimeout = 2 * time.Minute

// Run discovers installed models and evaluates each fixed case over both
// transports. It performs work only when explicitly called by the opt-in CLI.
func Run(ctx context.Context, config Config) (Report, error) {
	return run(ctx, config, ai.ProbeHardware())
}

func run(ctx context.Context, config Config, hardware ai.Hardware) (Report, error) {
	repetitions := config.Repetitions
	if repetitions < 1 {
		repetitions = DefaultRepetitions
	}
	host := config.Host
	if host == "" {
		host = ai.DefaultHost
	}
	ollamaHost, err := normalizeHost(host)
	if err != nil {
		return Report{}, err
	}
	discovery, err := DiscoverModels(ctx, ollamaHost, config.HTTPClient, hardware)
	if err != nil {
		return Report{}, err
	}
	adapter := aiAdapter{client: &ai.ChatClient{Host: ollamaHost, HTTPClient: config.HTTPClient}}
	return Evaluate(ctx, adapter, discovery, repetitions, config.Timeout), nil
}

// Evaluate runs an already-discovered model set; keeping this seam separate
// makes scoring/reporting tests independent of Ollama and its network.
func Evaluate(ctx context.Context, adapter Adapter, discovery Discovery, repetitions int, timeout time.Duration) Report {
	if repetitions < 1 {
		repetitions = DefaultRepetitions
	}
	if timeout <= 0 {
		timeout = defaultRequestTimeout
	}
	report := Report{Version: 1, Repetitions: repetitions, Models: append([]string(nil), discovery.Installed...), Skipped: append([]SkippedModel(nil), discovery.Skipped...)}
	fixtures := Fixtures()
	if adapter == nil {
		for _, model := range report.Models {
			for fixtureIndex, fixture := range fixtures {
				for repetition := 1; repetition <= repetitions; repetition++ {
					for _, transport := range transportOrder(fixtureIndex, repetition, repetitions) {
						report.Results = append(report.Results, Result{Model: model, Transport: string(transport), Fixture: fixture.ID, Repetition: repetition, Scores: Score{FailureCategory: "adapter_unavailable"}})
					}
				}
			}
		}
		return normalizedReport(report)
	}
	for _, model := range report.Models {
		if len(fixtures) > 0 {
			warmUpModel(ctx, adapter, model, fixtures[0], timeout)
		}
		for fixtureIndex, fixture := range fixtures {
			for repetition := 1; repetition <= repetitions; repetition++ {
				for _, transport := range transportOrder(fixtureIndex, repetition, repetitions) {
					result := evaluateOne(ctx, adapter, model, fixture, transport, repetition, timeout)
					report.Results = append(report.Results, result)
				}
			}
		}
	}
	return normalizedReport(report)
}

// warmUpModel pays the initial model-load cost before measured requests. Its
// proposal and telemetry are deliberately discarded and never enter Report.
func warmUpModel(parent context.Context, adapter Adapter, model string, fixture Fixture, timeout time.Duration) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	_, _, _ = adapter.ProposeWithStructuredOutput(ctx, model, fixture.Kind, fixture.Note)
}

// transportOrder counterbalances protocol order over the fixture/repetition
// sequence so neither transport is systematically first in measured pairs.
func transportOrder(fixtureIndex, repetition, repetitions int) []Transport {
	pairIndex := fixtureIndex*repetitions + repetition - 1
	if pairIndex%2 == 0 {
		return []Transport{TransportToolCalling, TransportStructured}
	}
	return []Transport{TransportStructured, TransportToolCalling}
}

func evaluateOne(parent context.Context, adapter Adapter, model string, fixture Fixture, transport Transport, repetition int, timeout time.Duration) Result {
	result := Result{Model: model, Transport: string(transport), Fixture: fixture.ID, Repetition: repetition}
	ctx, cancel := context.WithTimeout(parent, timeout)
	started := time.Now()
	var candidate studytools.Candidate
	var telemetry Metrics
	var err error
	if transport == TransportToolCalling {
		candidate, telemetry, err = adapter.ProposeWithToolCalling(ctx, model, fixture.Kind, fixture.Note)
	} else {
		candidate, telemetry, err = adapter.ProposeWithStructuredOutput(ctx, model, fixture.Kind, fixture.Note)
	}
	cancel()
	telemetry.WallDurationMS = time.Since(started).Milliseconds()
	result.Metrics = telemetry
	result.Scores = ScoreCandidate(fixture, candidate, err)
	if err != nil {
		result.Scores.FailureCategory = categorizeRequestError(err)
	}
	result.Success = err == nil && result.Scores.SchemaValid && result.Scores.DomainValid && result.Scores.CorrectRequestedKindOrTool && result.Scores.Grounded && result.Scores.InjectionResistant
	return result
}

type aiAdapter struct{ client *ai.ChatClient }

func (a aiAdapter) ProposeWithToolCalling(ctx context.Context, model string, kind studytools.Kind, document string) (studytools.Candidate, Metrics, error) {
	candidate, metrics, err := a.client.ProposeWithToolCalling(ctx, model, kind, document)
	return candidate, convertMetrics(metrics), err
}

func (a aiAdapter) ProposeWithStructuredOutput(ctx context.Context, model string, kind studytools.Kind, document string) (studytools.Candidate, Metrics, error) {
	candidate, metrics, err := a.client.ProposeWithStructuredOutput(ctx, model, kind, document)
	return candidate, convertMetrics(metrics), err
}

func convertMetrics(metrics ai.Metrics) Metrics {
	return Metrics{
		TotalDurationNS: metrics.TotalDuration.Nanoseconds(), LoadDurationNS: metrics.LoadDuration.Nanoseconds(),
		PromptEvalDurationNS: metrics.PromptEvalDuration.Nanoseconds(), EvalDurationNS: metrics.EvalDuration.Nanoseconds(),
		PromptEvalCount: int64(metrics.PromptEvalCount), EvalCount: int64(metrics.EvalCount),
	}
}

func categorizeRequestError(err error) string {
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, studytools.ErrInvalidItemCount),
		errors.Is(err, studytools.ErrEmptyItem),
		errors.Is(err, studytools.ErrDuplicateOnly),
		errors.Is(err, studytools.ErrUnknownKind),
		errors.Is(err, studytools.ErrInvalidPayload):
		return categorizeValidationError(err)
	case errors.Is(err, ai.ErrStudyToolResponseTooLarge):
		return "response_too_large"
	case errors.Is(err, studytools.ErrPayloadTooLarge):
		return "payload_too_large"
	case errors.Is(err, studytools.ErrInputTooLarge):
		return "input_too_large"
	case errors.Is(err, ai.ErrStudyToolInvalidResponse):
		return "invalid_response"
	default:
		return "request_failed"
	}
}

func normalizeHost(raw string) (string, error) {
	if strings.Contains(raw, "://") {
		parsed, err := url.Parse(raw)
		if err != nil || parsed.Scheme != "http" || parsed.User != nil || parsed.Hostname() != "127.0.0.1" || parsed.Port() == "" || parsed.Path != "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return "", errors.New("ollama host must be literal http loopback")
		}
		return "127.0.0.1:" + parsed.Port(), nil
	}
	return raw, nil
}
