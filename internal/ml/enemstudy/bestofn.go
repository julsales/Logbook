package enemstudy

import (
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
)

// originalModel marks a stored question that is the ENEM question itself and
// not something a model wrote.
const originalModel = "enem-original"

// derivation is one base question, its N candidates and what judged them.
type derivation struct {
	base   enem.Question
	pairs  []derived.Pair
	judged []map[string]float64
}

// bestCandidate picks the candidate the student gets for one base question
// (Best-of-N, Logbook-ML ADR 0016): the one with the lowest P(invalid) among
// those that pass and can be shown in a quiz, or -1 for the original ENEM
// question. When the classifier scored none and no judge was needed, the check
// is not available and the first showable candidate is served unfiltered.
func bestCandidate(verdicts []Verdict, showable []bool, judgeRequired bool) int {
	best, first, scored := -1, -1, false
	for i, v := range verdicts {
		if v.Decision != DecisionUnfiltered {
			scored = true
		}
		if !showable[i] {
			continue
		}
		if first < 0 {
			first = i
		}
		if v.Decision == DecisionApproved && (best < 0 || v.PInvalid < verdicts[best].PInvalid) {
			best = i
		}
	}
	if !scored && !judgeRequired {
		return first
	}
	return best
}
