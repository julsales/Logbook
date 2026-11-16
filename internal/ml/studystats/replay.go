package studystats

import (
	"math"
	"sort"
	"time"

	"logbook/internal/review"
)

// logEntry is one stored review, in the order it happened.
type logEntry struct {
	ReviewItemID int64
	CreatedAt    time.Time // when the card entered review
	ReviewedAt   time.Time
	Rating       string // again | hard | good | easy
}

// FSRSEvaluation compares FSRS's recall predictions with a constant prediction
// over the student's real review log, replayed in temporal order.
type FSRSEvaluation struct {
	// Reviews is how many reviews were scored: those where the card had been
	// reviewed before, so FSRS had a prediction to make.
	Reviews         int     `json:"reviews"`
	LogLoss         float64 `json:"logLoss"`
	ConstantLogLoss float64 `json:"constantLogLoss"`
	// Real marks the result as computed over real use, never synthetic data.
	Real bool `json:"real"`
}

// Better reports whether FSRS beat the constant prediction on at least one review.
func (e FSRSEvaluation) Better() bool { return e.Reviews > 0 && e.LogLoss < e.ConstantLogLoss }

const probabilityClip = 1e-6

// replay scores each review before applying it: FSRS predicts the recall
// probability from the card state so far, the constant baseline predicts the
// recall rate of every earlier review (0.5 before any). A rating other than
// "again" counts as recalled.
func replay(scheduler *review.Scheduler, entries []logEntry) FSRSEvaluation {
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].ReviewedAt.Before(entries[j].ReviewedAt) })
	cards := make(map[int64]review.Payload, len(entries))
	seen, recalled := 0, 0
	var fsrsLoss, constantLoss float64
	result := FSRSEvaluation{Real: true}
	for _, entry := range entries {
		payload, ok := cards[entry.ReviewItemID]
		if !ok {
			payload = scheduler.NewPayload(entry.ReviewItemID, entry.CreatedAt)
		}
		outcome := entry.Rating != "again"
		if p, predicted := scheduler.Retrievability(payload.Card, entry.ReviewedAt); predicted {
			constant := 0.5
			if seen > 0 {
				constant = float64(recalled) / float64(seen)
			}
			fsrsLoss += logLoss(p, outcome)
			constantLoss += logLoss(constant, outcome)
			result.Reviews++
		}
		seen++
		if outcome {
			recalled++
		}
		next, err := scheduler.Rate(payload, entry.Rating, entry.ReviewedAt)
		if err != nil {
			continue // unknown rating in an old log: keep the card state as is
		}
		cards[entry.ReviewItemID] = next
	}
	if result.Reviews > 0 {
		result.LogLoss = fsrsLoss / float64(result.Reviews)
		result.ConstantLogLoss = constantLoss / float64(result.Reviews)
	}
	return result
}

func logLoss(p float64, outcome bool) float64 {
	p = math.Min(math.Max(p, probabilityClip), 1-probabilityClip)
	if outcome {
		return -math.Log(p)
	}
	return -math.Log(1 - p)
}
