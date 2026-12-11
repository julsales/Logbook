package enemstudy

import (
	"context"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"

	"logbook/internal/ai"
	"logbook/internal/ml/derived"
	"logbook/internal/ml/enem"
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
	Run(ctx context.Context, judgeModel string, reasoning, blind bool, generator string, items []judge.Item, progress func(done, total int)) ([]*judge.Verdict, error)
	// Release frees the models from memory.
	Release(ctx context.Context, modelIDs ...string) error
}

// Judging connects the local judge models.
type Judging struct {
	Runner JudgeRunner
	// Installed lists the models Ollama has.
	Installed func(ctx context.Context) ([]string, error)
	// Hardware is the memory the judge has to fit in.
	Hardware func() ai.Hardware
}

// JudgeStatus says which judge model checks the questions of a generator.
type JudgeStatus struct {
	// Required is set when a judge has to be downloaded and run.
	Required  bool    `json:"required"`
	Model     string  `json:"model"`
	Installed bool    `json:"installed"`
	SizeGB    float64 `json:"sizeGb"`
	// Unchecked is set when the model needs a judge but none it has a
	// classifier for can check this generator here: the original ENEM
	// questions are served instead of unchecked ones.
	Unchecked bool `json:"unchecked,omitempty"`
	// BelowMinimum is set when the computer's memory is why: it does not meet
	// the minimum requirements for the ENEM feature to work fully.
	BelowMinimum bool `json:"belowMinimum,omitempty"`
	// TooLarge names the judge that could check, if it fit the memory.
	TooLarge string `json:"tooLarge,omitempty"`
	// MemoryGB is what TooLarge needs once loaded.
	MemoryGB float64 `json:"memoryGb,omitempty"`
}

// checker scores the candidates of one base question.
type checker interface {
	Check(ctx context.Context, base enem.Question, pairs []derived.Pair, judged ...map[string]float64) ([]Verdict, error)
}

// plan is how one generation checks its questions.
type plan struct {
	judge     string  // empty when no judge runs
	reasoning bool    // the judge reasons, as in the training
	blind     bool    // the judge solves without seeing the generator's key
	check     checker // the classifier fitted on that judge's verdicts
	unchecked bool    // serve the original questions only
}

// SetJudging connects the local judges used by a classifier that reads them.
func (s *Service) SetJudging(judging Judging) { s.judging = judging }

// JudgeStatus reports how ENEM questions written by modelID are checked.
// Nothing is required unless the installed model reads judge features.
func (s *Service) JudgeStatus(ctx context.Context, modelID string) (JudgeStatus, error) {
	status, _, err := s.judgeStatus(ctx, modelID)
	return status, err
}

func (s *Service) judgeStatus(ctx context.Context, modelID string) (JudgeStatus, plan, error) {
	judges := s.filter.Judges()
	if len(judges) == 0 {
		return JudgeStatus{}, plan{check: s.filter}, nil
	}
	if s.judging.Runner == nil || s.judging.Installed == nil || s.judging.Hardware == nil {
		return JudgeStatus{}, plan{}, errNoJudging
	}
	available := make([]string, len(judges))
	for i, j := range judges {
		available[i] = j.Model
	}
	pick := judge.For(modelID, available, s.judging.Hardware())
	if pick.Model == "" {
		return uncheckedStatus(pick), plan{unchecked: true}, nil
	}
	status := JudgeStatus{Required: true, Model: pick.Model}
	for _, entry := range ai.ChatCatalog() {
		if entry.ID == status.Model {
			status.SizeGB = entry.WeightGB
		}
	}
	installed, err := s.judging.Installed(ctx)
	if err != nil {
		return JudgeStatus{}, plan{}, fmt.Errorf("list installed models: %w", err)
	}
	status.Installed = slices.Contains(installed, status.Model)
	chosen := judges[slices.Index(available, pick.Model)]
	return status, plan{judge: pick.Model, reasoning: chosen.Reasoning, blind: chosen.Blind, check: chosen.Filter}, nil
}

// uncheckedStatus says why nothing can check, with the memory it would take.
func uncheckedStatus(pick judge.Pick) JudgeStatus {
	return JudgeStatus{
		Unchecked: true, BelowMinimum: pick.BelowMinimum, TooLarge: pick.TooLarge,
		MemoryGB: math.Round(judge.NeedGB(pick.TooLarge)*10) / 10,
	}
}

// requireJudge plans how a generation with modelID is checked, and refuses to
// start while the judge it needs is not downloaded, so questions are never
// served unchecked without the student knowing.
func (s *Service) requireJudge(ctx context.Context, modelID string) (plan, error) {
	status, planned, err := s.judgeStatus(ctx, modelID)
	if err != nil {
		return plan{}, err
	}
	if status.Required && !status.Installed {
		return plan{}, fmt.Errorf("%w: %s", ErrJudgeMissing, status.Model)
	}
	return planned, nil
}

// judgeAll returns the judge features of every candidate of every generation,
// aligned with generations and their pairs. The judge reads all of them in one
// pass, so the models are swapped once. A pair it cannot read gets none.
func (s *Service) judgeAll(ctx context.Context, checking plan, generator string, bases []derivation, emit func(int, int, string)) error {
	var items []judge.Item
	for _, d := range bases {
		for _, pair := range d.pairs {
			items = append(items, judge.Item{Base: d.base, Pair: pair})
		}
	}
	if len(items) == 0 {
		return nil
	}
	emit(0, len(items), "checking ENEM questions")
	verdicts, err := s.judging.Runner.Run(ctx, checking.judge, checking.reasoning, checking.blind, generator, items, func(done, total int) {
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
