package enemstudy

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/ml/judge"
)

var (
	// ErrJudgeMissing means the classifier needs the verdict of a judge model
	// that is not downloaded yet.
	ErrJudgeMissing = errors.New("download the judge model to create ENEM questions")
	errNoJudging    = errors.New("the judge model cannot be run")
)

// JudgeRunner asks one local judge about derived questions (*judge.Runner).
type JudgeRunner interface {
	Run(ctx context.Context, judgeModel, generator string, items []judge.Item, progress func(done, total int)) ([]*judge.Verdict, error)
}

// Judging connects the local judge models.
type Judging struct {
	Runner JudgeRunner
	// Installed lists the models Ollama has.
	Installed func(ctx context.Context) ([]string, error)
}

// JudgeStatus says which judge model checks the questions of a generator.
type JudgeStatus struct {
	Required  bool    `json:"required"`
	Model     string  `json:"model"`
	Installed bool    `json:"installed"`
	SizeGB    float64 `json:"sizeGb"`
}

// SetJudging connects the local judges used by a classifier that reads them.
func (s *Service) SetJudging(judging Judging) { s.judging = judging }

// JudgeStatus reports whether generating with modelID needs a judge model and
// whether it is downloaded. Nothing is required unless the installed
// classifier reads judge features.
func (s *Service) JudgeStatus(ctx context.Context, modelID string) (JudgeStatus, error) {
	trained, needed := s.filter.Judge()
	if !needed {
		return JudgeStatus{}, nil
	}
	if s.judging.Runner == nil || s.judging.Installed == nil {
		return JudgeStatus{}, errNoJudging
	}
	status := JudgeStatus{Required: true, Model: judge.For(modelID, trained)}
	for _, entry := range ai.ChatCatalog() {
		if entry.ID == status.Model {
			status.SizeGB = entry.WeightGB
		}
	}
	installed, err := s.judging.Installed(ctx)
	if err != nil {
		return JudgeStatus{}, fmt.Errorf("list installed models: %w", err)
	}
	status.Installed = slices.Contains(installed, status.Model)
	return status, nil
}

// requireJudge returns the judge a generation with modelID uses, empty when
// none is needed, and refuses to start while it is not downloaded, so
// questions are never served unchecked without the student knowing.
func (s *Service) requireJudge(ctx context.Context, modelID string) (string, error) {
	status, err := s.JudgeStatus(ctx, modelID)
	if err != nil || !status.Required {
		return "", err
	}
	if !status.Installed {
		return "", fmt.Errorf("%w: %s", ErrJudgeMissing, status.Model)
	}
	return status.Model, nil
}

// judgeAll returns the judge features of every candidate of every generation,
// aligned with generations and their pairs. The judge reads all of them in one
// pass, so the models are swapped once. A pair it cannot read gets none.
func (s *Service) judgeAll(ctx context.Context, judgeModel, generator string, bases []derivation, emit func(int, int, string)) error {
	var items []judge.Item
	for _, d := range bases {
		for _, pair := range d.pairs {
			items = append(items, judge.Item{Base: d.base, Pair: pair})
		}
	}
	if len(items) == 0 {
		return nil
	}
	verdicts, err := s.judging.Runner.Run(ctx, judgeModel, generator, items, func(done, total int) {
		emit(done, total, "checking ENEM questions")
	})
	if err != nil {
		return err
	}
	if len(verdicts) != len(items) {
		return fmt.Errorf("judge returned %d verdicts for %d questions", len(verdicts), len(items))
	}
	next := 0
	for i := range bases {
		bases[i].judged = make([]map[string]float64, len(bases[i].pairs))
		for j, pair := range bases[i].pairs {
			if judge.Judgeable(pair) {
				bases[i].judged[j] = judge.Features(verdicts[next], pair.Key)
			}
			next++
		}
	}
	return nil
}

// judgeMessage names the judge in the error the UI shows.
func judgeMessage(err error) string {
	message := err.Error()
	if i := strings.Index(message, judge.ErrNoAnswer.Error()); i >= 0 {
		return message[i:]
	}
	return message
}
