package quizgen

import (
	"fmt"

	"logbook/internal/quizzes"
)

// The pedagogical model shared by both question types: retrieval practice
// over the note at three Bloom levels, with one defensible answer.
const pedagogy = `You write retrieval-practice questions that help a student remember and use what the note teaches.
Rules for every question:
- Answer it only from the note: every fact the question needs, and its answer, must be in the note. Do not use outside knowledge.
- Mix three Bloom levels: recall (a fact, term or definition stated in the note), understanding (explain, compare or classify an idea from the note in other words) and application (use an idea from the note in a short new situation). Write about a third at each level and label each question with its level in the "bloom" field.
- Each question has exactly one unambiguous correct answer that a careful reader of the note would agree with.
- The question must not give away its answer: do not copy the sentence that holds the answer with one word removed, and never put the answer in the question.
- Ask about the important ideas of the note, each question about a different idea. Do not ask about formatting, headings or the note itself.
- Write a one- or two-sentence "explanation" of why the answer is right, based on the note.`

const multipleChoiceRules = `Write %d multiple-choice questions.
- Each question has 4 alternatives and exactly one has "correct": true.
- The 3 distractors are plausible: each one is a common misconception or a typical mistake of a student who has not mastered the idea, never absurd, joking or obviously wrong.
- All alternatives have the same grammatical form and a similar length, and none repeats another. Do not use "all of the above" or "none of the above".
Reply only with JSON matching the schema.`

const typedRules = `Write %d short-answer questions the student answers by typing.
- The answer is one to four words taken from the note (a term, name, number or short phrase), so it can be checked exactly; no yes/no questions.
- The question names exactly what to type, so only one answer fits.
Reply only with JSON matching the schema.`

func instructionsFor(itemType quizzes.ItemType, count int) string {
	rules := typedRules
	if itemType == quizzes.ItemMultipleChoice {
		rules = multipleChoiceRules
	}
	return pedagogy + "\n\n" + fmt.Sprintf(rules, count)
}

var bloomLevels = []string{"recall", "understanding", "application"}

func schemaFor(itemType quizzes.ItemType, count int) map[string]any {
	properties := map[string]any{
		"bloom":       map[string]any{"type": "string", "enum": bloomLevels},
		"prompt":      map[string]any{"type": "string"},
		"explanation": map[string]any{"type": "string"},
	}
	required := []string{"bloom", "prompt", "explanation"}
	if itemType == quizzes.ItemMultipleChoice {
		properties["alternatives"] = map[string]any{
			"type": "array", "minItems": quizzes.MinAlternatives, "maxItems": quizzes.MaxAlternatives,
			"items": map[string]any{
				"type":                 "object",
				"properties":           map[string]any{"text": map[string]any{"type": "string"}, "correct": map[string]any{"type": "boolean"}},
				"required":             []string{"text", "correct"},
				"additionalProperties": false,
			},
		}
		required = append(required, "alternatives")
	} else {
		properties["answer"] = map[string]any{"type": "string"}
		required = append(required, "answer")
	}
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"questions": map[string]any{
				"type": "array", "minItems": 1, "maxItems": count,
				"items": map[string]any{"type": "object", "properties": properties, "required": required, "additionalProperties": false},
			},
		},
		"required":             []string{"questions"},
		"additionalProperties": false,
	}
}
