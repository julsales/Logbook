// Package derived generates, checks, and summarizes the three derived
// questions a local LLM writes from each ENEM base question (ML track Front A,
// RF02 in Logbook-ML docs/specs/ml-track.md).
package derived

// PerBase is how many derived questions each base question must produce.
const PerBase = 3

// Alternatives is how many options a derived multiple-choice question has, as in the ENEM.
const Alternatives = 5

// Signals are cheap per-item checks kept with every derived question, both as
// filters and as material for EDA and classifier features. The training
// dataset is generated in Logbook-ML, which writes them; this package only
// reads them.
type Signals struct {
	Computed       bool    `json:"computed"`                // the answer came from the calculator
	Expression     string  `json:"expression,omitempty"`    // the arithmetic the model wrote
	MaxSimilarity  float64 `json:"maxSimilarity,omitempty"` // highest cosine between the key and a distractor
	SolverPick     string  `json:"solverPick,omitempty"`    // letter the self-check chose
	SolverMultiple bool    `json:"solverMultiple,omitempty"`
	Skill          string  `json:"skill,omitempty"` // reading skill the command targets
	Quote          string  `json:"quote,omitempty"` // passage the model cites for the key
	QuoteFound     bool    `json:"quoteFound"`      // the passage exists in the support text
	// Verifier and VerifierCorrect record the external check: which letters
	// the verifier judged correct (the item passes with exactly the key).
	Verifier        string   `json:"verifier,omitempty"`
	VerifierCorrect []string `json:"verifierCorrect,omitempty"`
	// CommandAgrees is the verifier's judgment, once per item, that the
	// alternatives complete the command with no adjustment; nil when not judged.
	CommandAgrees *bool `json:"commandAgrees,omitempty"`
}

// Rejected is an assembled item a check discarded, kept for analysis.
type Rejected struct {
	Pair
	Reason string `json:"reason"`
}

// Pair is one derived multiple-choice question: the question, its five
// alternatives (A–E, without letter labels), the letter of the correct one,
// and Answer, the correct alternative's text. Downstream code that only needs
// a question and its answer (features, quiz, flashcards) reads Answer.
type Pair struct {
	Question     string   `json:"question"`
	Alternatives []string `json:"alternatives,omitempty"`
	Key          string   `json:"key,omitempty"`
	Answer       string   `json:"answer"`
	Signals      *Signals `json:"signals,omitempty"`
	// Context is the support text the question is about (the original ENEM
	// text for staged questions); shown above the question.
	Context string `json:"context,omitempty"`
}

// Generation is one model's attempt at deriving questions from a base question.
// Pairs are kept only when the output had a valid format.
type Generation struct {
	BaseID string `json:"baseId"`
	Split  string `json:"split"`
	Area   string `json:"area"`
	Model  string `json:"model"`
	Pairs  []Pair `json:"pairs,omitempty"`
	// Rejected holds assembled items a check discarded (staged generator only).
	Rejected    []Rejected `json:"rejected,omitempty"`
	FormatValid bool       `json:"formatValid"`
	FormatError string     `json:"formatError,omitempty"`
	Diverse     bool       `json:"diverse"`
	Seconds     float64    `json:"seconds"`
	Synthetic   bool       `json:"synthetic"`
}

// Key identifies a generation so interrupted runs can resume.
func (g Generation) Key() string {
	return g.Model + "\x00" + g.BaseID
}
