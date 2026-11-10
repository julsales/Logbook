package studystats

import (
	"math"
	"testing"
	"time"

	"logbook/internal/review"
)

func TestReplayScoresOnlyReviewsWithAPriorStateAndBeatsAConstantOnEasyRecall(t *testing.T) {
	scheduler := review.NewScheduler()
	start := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	var entries []logEntry
	// Ten cards, each first rated good, then recalled again when FSRS says they
	// are still well retained (one day later).
	for card := int64(1); card <= 10; card++ {
		entries = append(entries,
			logEntry{ReviewItemID: card, CreatedAt: start, ReviewedAt: start.Add(time.Duration(card) * time.Minute), Rating: "good"},
			logEntry{ReviewItemID: card, CreatedAt: start, ReviewedAt: start.Add(24*time.Hour + time.Duration(card)*time.Minute), Rating: "good"},
		)
	}
	// One lapse long after the card was due, where FSRS predicts low recall.
	entries = append(entries, logEntry{ReviewItemID: 1, CreatedAt: start, ReviewedAt: start.Add(400 * 24 * time.Hour), Rating: "again"})
	// Deliberately shuffled: replay must order by time itself.
	entries[0], entries[len(entries)-1] = entries[len(entries)-1], entries[0]

	result := replay(scheduler, entries)
	if !result.Real {
		t.Fatal("evaluation must be marked as real data")
	}
	if result.Reviews != 11 {
		t.Fatalf("Reviews = %d, want 11 scored (first reviews have no prediction)", result.Reviews)
	}
	if math.IsNaN(result.LogLoss) || math.IsInf(result.LogLoss, 0) || result.LogLoss <= 0 {
		t.Fatalf("LogLoss = %v, want a finite positive value", result.LogLoss)
	}
	if !result.Better() {
		t.Fatalf("FSRS log loss %.3f should beat the constant prediction %.3f on this log", result.LogLoss, result.ConstantLogLoss)
	}
}

func TestReplayWithoutRepeatedReviewsScoresNothing(t *testing.T) {
	scheduler := review.NewScheduler()
	now := time.Now().UTC()
	result := replay(scheduler, []logEntry{{ReviewItemID: 1, CreatedAt: now, ReviewedAt: now, Rating: "good"}})
	if result.Reviews != 0 || result.LogLoss != 0 || result.ConstantLogLoss != 0 || result.Better() {
		t.Fatalf("result = %+v, want nothing scored", result)
	}
}

func TestLogLossClipsExtremeProbabilities(t *testing.T) {
	if got := logLoss(0.9, true); math.Abs(got+math.Log(0.9)) > 1e-12 {
		t.Fatalf("logLoss(0.9, recalled) = %v", got)
	}
	if got := logLoss(1, false); math.IsInf(got, 0) {
		t.Fatal("logLoss must clip p=1 on a lapse instead of returning +Inf")
	}
}
