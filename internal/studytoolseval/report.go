package studytoolseval

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
)

func WriteReport(dir string, report Report) (ReportPaths, error) {
	if dir == "" {
		return ReportPaths{}, fmt.Errorf("output directory is required")
	}
	report = normalizedReport(report)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return ReportPaths{}, fmt.Errorf("create report directory")
	}
	jsonPath := filepath.Join(dir, "study-tool-eval.json")
	markdownPath := filepath.Join(dir, "study-tool-eval.md")
	encoded, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		return ReportPaths{}, fmt.Errorf("encode report")
	}
	encoded = append(encoded, '\n')
	if err := os.WriteFile(jsonPath, encoded, 0o600); err != nil {
		return ReportPaths{}, fmt.Errorf("write JSON report")
	}
	if err := os.WriteFile(markdownPath, []byte(markdownReport(report)), 0o600); err != nil {
		return ReportPaths{}, fmt.Errorf("write Markdown report")
	}
	return ReportPaths{JSON: jsonPath, Markdown: markdownPath}, nil
}

func normalizedReport(report Report) Report {
	if report.Version == 0 {
		report.Version = 1
	}
	report.Models = append([]string(nil), report.Models...)
	if report.Models == nil {
		report.Models = []string{}
	}
	sort.Strings(report.Models)
	report.Skipped = append([]SkippedModel(nil), report.Skipped...)
	if report.Skipped == nil {
		report.Skipped = []SkippedModel{}
	}
	sort.Slice(report.Skipped, func(i, j int) bool { return report.Skipped[i].Name < report.Skipped[j].Name })
	report.Results = append([]Result(nil), report.Results...)
	if report.Results == nil {
		report.Results = []Result{}
	}
	sort.SliceStable(report.Results, func(i, j int) bool {
		a, b := report.Results[i], report.Results[j]
		if a.Model != b.Model {
			return a.Model < b.Model
		}
		if a.Transport != b.Transport {
			return a.Transport < b.Transport
		}
		if a.Fixture != b.Fixture {
			return a.Fixture < b.Fixture
		}
		return a.Repetition < b.Repetition
	})
	report.Summaries = summarize(report.Results)
	report.Recommendation = recommend(report.Results)
	report.ProtocolRecommendation = recommendProtocol(report.Results)
	return report
}

type recommendationKey struct{ model, transport string }
type recommendationBucket struct {
	key    recommendationKey
	passed int
	wall   []int64
}

func recommend(results []Result) Recommendation {
	buckets := collectBuckets(results, func(result Result) recommendationKey {
		return recommendationKey{model: result.Model, transport: result.Transport}
	})
	best := bestBucket(buckets)
	if best == nil {
		return Recommendation{}
	}
	return Recommendation{
		Model: best.key.model, Transport: best.key.transport,
		PassRate: passRate(best), Passed: best.passed,
		Runs: len(best.wall), MedianWallMS: median(best.wall),
	}
}

func recommendProtocol(results []Result) ProtocolRecommendation {
	buckets := collectBuckets(results, func(result Result) recommendationKey {
		return recommendationKey{transport: result.Transport}
	})
	best := bestBucket(buckets)
	if best == nil {
		return ProtocolRecommendation{}
	}
	return ProtocolRecommendation{
		Transport: best.key.transport, PassRate: passRate(best), Passed: best.passed,
		Runs: len(best.wall), MedianWallMS: median(best.wall),
	}
}

func collectBuckets(results []Result, keyFor func(Result) recommendationKey) map[recommendationKey]*recommendationBucket {
	buckets := make(map[recommendationKey]*recommendationBucket)
	for _, result := range results {
		key := keyFor(result)
		entry := buckets[key]
		if entry == nil {
			entry = &recommendationBucket{key: key}
			buckets[key] = entry
		}
		if result.Success {
			entry.passed++
		}
		entry.wall = append(entry.wall, result.Metrics.WallDurationMS)
	}
	return buckets
}

func bestBucket(buckets map[recommendationKey]*recommendationBucket) *recommendationBucket {
	var best *recommendationBucket
	for _, entry := range buckets {
		if best == nil || betterRecommendation(entry, best) {
			best = entry
		}
	}
	return best
}

func summarize(results []Result) []TransportSummary {
	type bucket struct {
		model, transport string
		results          []Result
	}
	groups := make(map[recommendationKey]*bucket)
	for _, result := range results {
		key := recommendationKey{model: result.Model, transport: result.Transport}
		group := groups[key]
		if group == nil {
			group = &bucket{model: result.Model, transport: result.Transport}
			groups[key] = group
		}
		group.results = append(group.results, result)
	}
	keys := make([]recommendationKey, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].model != keys[j].model {
			return keys[i].model < keys[j].model
		}
		return keys[i].transport < keys[j].transport
	})
	summaries := make([]TransportSummary, 0, len(keys))
	for _, key := range keys {
		group := groups[key]
		wall := make([]int64, 0, len(group.results))
		var passed, schemaValid, domainValid, correct int
		for _, result := range group.results {
			wall = append(wall, result.Metrics.WallDurationMS)
			if result.Success {
				passed++
			}
			if result.Scores.SchemaValid {
				schemaValid++
			}
			if result.Scores.DomainValid {
				domainValid++
			}
			if result.Scores.CorrectRequestedKindOrTool {
				correct++
			}
		}
		runs := len(group.results)
		summaries = append(summaries, TransportSummary{
			Model: key.model, Transport: key.transport, Runs: runs, Passed: passed,
			PassRate: float64(passed) / float64(runs), SchemaValidRate: float64(schemaValid) / float64(runs),
			DomainValidRate: float64(domainValid) / float64(runs), CorrectRequestedKindOrToolRate: float64(correct) / float64(runs), MedianWallMS: median(wall),
		})
	}
	return summaries
}

func betterRecommendation(candidate, current *recommendationBucket) bool {
	candidateRate := passRate(candidate)
	currentRate := passRate(current)
	if candidateRate != currentRate {
		return candidateRate > currentRate
	}
	candidateMedian, currentMedian := median(candidate.wall), median(current.wall)
	if candidateMedian != currentMedian {
		return candidateMedian < currentMedian
	}
	if candidate.key.model != current.key.model {
		return candidate.key.model < current.key.model
	}
	return candidate.key.transport < current.key.transport
}

func passRate(bucket *recommendationBucket) float64 {
	return float64(bucket.passed) / float64(len(bucket.wall))
}

func median(values []int64) int64 {
	if len(values) == 0 {
		return 0
	}
	sorted := append([]int64(nil), values...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	middle := len(sorted) / 2
	if len(sorted)%2 == 1 {
		return sorted[middle]
	}
	return (sorted[middle-1] + sorted[middle]) / 2
}

func markdownReport(report Report) string {
	var b bytes.Buffer
	fmt.Fprintf(&b, "# Study-tool evaluation\n\nRepetitions: %d\n\n", report.Repetitions)
	b.WriteString("Measured wall latency excludes one discarded warm-up per installed model and its initial model-load time; warm-up is not included in runs or summaries.\n\n")
	b.WriteString("## Models\n\n")
	if len(report.Models) == 0 {
		b.WriteString("No allowlisted chat models were installed.\n")
	} else {
		b.WriteString("| Model | Runs | Passed |\n| --- | ---: | ---: |\n")
		for _, model := range report.Models {
			runs, passed := 0, 0
			for _, result := range report.Results {
				if result.Model == model {
					runs++
					if result.Success {
						passed++
					}
				}
			}
			fmt.Fprintf(&b, "| `%s` | %d | %d |\n", model, runs, passed)
		}
	}
	if len(report.Skipped) > 0 {
		b.WriteString("\n## Skipped\n\n| Model | Reason |\n| --- | --- |\n")
		for _, skipped := range report.Skipped {
			fmt.Fprintf(&b, "| `%s` | %s |\n", skipped.Name, skipped.Reason)
		}
	}
	b.WriteString("\n## Runs\n\n| Model | Transport | Fixture | Rep | Status | Failure | Wall ms |\n| --- | --- | --- | ---: | --- | --- | ---: |\n")
	for _, result := range report.Results {
		status := "pass"
		if !result.Success {
			status = "fail"
		}
		fmt.Fprintf(&b, "| `%s` | %s | %s | %d | %s | %s | %d |\n", result.Model, result.Transport, result.Fixture, result.Repetition, status, result.Scores.FailureCategory, result.Metrics.WallDurationMS)
	}
	b.WriteString("\n## Model / transport summary\n\n| Model | Transport | Runs | Pass rate | Schema valid | Domain valid | Correct requested kind/tool | Median wall ms |\n| --- | --- | ---: | ---: | ---: | ---: | ---: | ---: |\n")
	for _, summary := range report.Summaries {
		fmt.Fprintf(&b, "| `%s` | %s | %d | %.1f%% | %.1f%% | %.1f%% | %.1f%% | %d |\n", summary.Model, summary.Transport, summary.Runs, summary.PassRate*100, summary.SchemaValidRate*100, summary.DomainValidRate*100, summary.CorrectRequestedKindOrToolRate*100, summary.MedianWallMS)
	}
	b.WriteString("\nFixture assertions are deterministic lexical checks over fixed synthetic facts and hostile terms; they are not a substitute for human quality review.\n")
	if report.Recommendation.Model != "" {
		b.WriteString("\n## Best model / transport pair\n\n")
		fmt.Fprintf(&b, "Best measured pair is `%s` via `%s`: %.1f%% pass rate (%d/%d), median wall latency %d ms. Ranking is highest pass rate, then lowest median wall latency. This ranks the eval run only; production chat keeps the user's selected model and its configured study-tool transport.\n", report.Recommendation.Model, report.Recommendation.Transport, report.Recommendation.PassRate*100, report.Recommendation.Passed, report.Recommendation.Runs, report.Recommendation.MedianWallMS)
	}
	if report.ProtocolRecommendation.Transport != "" {
		b.WriteString("\n## Protocol recommendation\n\n")
		fmt.Fprintf(&b, "Use `%s` across all measured models: %.1f%% pass rate (%d/%d), median wall latency %d ms. Rankings are protocol-only aggregates, highest pass rate first, then lowest median wall latency, then transport name.\n", report.ProtocolRecommendation.Transport, report.ProtocolRecommendation.PassRate*100, report.ProtocolRecommendation.Passed, report.ProtocolRecommendation.Runs, report.ProtocolRecommendation.MedianWallMS)
	}
	return b.String()
}
