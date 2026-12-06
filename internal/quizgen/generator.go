package quizgen

import (
	"context"
	"fmt"
	"math/rand/v2"

	"logbook/internal/quizzes"
)

// Completer sends trusted instructions, the delimited note and a JSON schema
// to a local model and returns its raw reply (*ai.ChatClient).
type Completer interface {
	CompleteStructured(ctx context.Context, modelID, instructions, document string, schema map[string]any) (string, error)
}

// Counts is how many questions of each type to ask for.
type Counts struct {
	MultipleChoice int `json:"multipleChoice"`
	Typed          int `json:"typed"`
}

type Result struct {
	Items []quizzes.ItemInput
	// Rejected counts returned items dropped by validation.
	Rejected int
	// FailedCalls counts question types whose call or reply failed as a whole.
	FailedCalls int
}

// Generator asks for each question type in its own call, with its own schema,
// and combines what survives validation: multiple choice first, then typed.
type Generator struct {
	Client Completer
	// Shuffle reorders multiple-choice alternatives (rand.Shuffle when nil),
	// so the correct one is not always where the model put it.
	Shuffle func(n int, swap func(i, j int))
}

func (g Generator) Generate(ctx context.Context, modelID, document string, counts Counts) (Result, error) {
	var result Result
	for _, part := range []struct {
		itemType quizzes.ItemType
		count    int
	}{{quizzes.ItemMultipleChoice, counts.MultipleChoice}, {quizzes.ItemTyped, counts.Typed}} {
		if part.count <= 0 {
			continue
		}
		decoded, err := g.generateType(ctx, modelID, document, part.itemType, part.count)
		if ctxErr := ctx.Err(); ctxErr != nil {
			return Result{}, ctxErr
		}
		result.Rejected += len(decoded.Rejected)
		if err != nil {
			result.FailedCalls++
			continue
		}
		items := decoded.Items
		if len(items) > part.count {
			result.Rejected += len(items) - part.count
			items = items[:part.count]
		}
		result.Items = append(result.Items, items...)
	}
	if len(result.Items) == 0 {
		return result, fmt.Errorf("%w; try again or choose another model", ErrNoValidItems)
	}
	return result, nil
}

func (g Generator) generateType(ctx context.Context, modelID, document string, itemType quizzes.ItemType, count int) (Decoded, error) {
	reply, err := g.Client.CompleteStructured(ctx, modelID, instructionsFor(itemType, count), document, schemaFor(itemType, count))
	if err != nil {
		return Decoded{}, err
	}
	cleaned, err := CleanJSON(reply)
	if err != nil {
		return Decoded{}, err
	}
	decoded, err := DecodeItems(itemType, cleaned)
	if err != nil {
		return decoded, err
	}
	for i := range decoded.Items {
		g.shuffle(decoded.Items[i].Alternatives)
	}
	return decoded, nil
}

func (g Generator) shuffle(alternatives []quizzes.Alternative) {
	shuffle := g.Shuffle
	if shuffle == nil {
		shuffle = rand.Shuffle
	}
	shuffle(len(alternatives), func(i, j int) { alternatives[i], alternatives[j] = alternatives[j], alternatives[i] })
}
