package derived

import (
	"math/rand/v2"
	"sort"

	"logbook/internal/ml/enem"
)

const (
	SplitDev  = "dev"
	SplitTest = "test"
)

// BaseQuestion is a base question tagged with its experiment split.
type BaseQuestion struct {
	Split    string        `json:"split"`
	Question enem.Question `json:"question"`
}

// StratifiedSample picks n questions balanced across ENEM areas: areas take
// turns in a fixed order, each contributing its next shuffled question, so an
// area with too few questions leaves its share to the others. The same seed
// always yields the same sample.
func StratifiedSample(questions []enem.Question, n int, seed uint64) []enem.Question {
	if n <= 0 {
		return nil
	}
	byArea := map[enem.Area][]enem.Question{}
	for _, q := range questions {
		byArea[q.Area] = append(byArea[q.Area], q)
	}
	rng := rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
	for _, area := range enem.Areas {
		pool := byArea[area]
		sort.Slice(pool, func(i, j int) bool { return pool[i].ID < pool[j].ID })
		rng.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	}

	sample := make([]enem.Question, 0, n)
	for len(sample) < n {
		progressed := false
		for _, area := range enem.Areas {
			if len(sample) == n {
				break
			}
			if pool := byArea[area]; len(pool) > 0 {
				sample = append(sample, pool[0])
				byArea[area] = pool[1:]
				progressed = true
			}
		}
		if !progressed {
			break
		}
	}
	return sample
}
