// Package labeling holds the records of the labeling workflow that the Logbook
// still reads. Sheets, agreement and the final dataset are produced by
// Logbook-ML (src/geracao/rotulagem.py); classify-features reads labelled.jsonl.
package labeling

// Item is one derived question that was labeled.
type Item struct {
	ItemID   string `json:"itemId"`
	BaseID   string `json:"baseId"`
	Split    string `json:"split"`
	Area     string `json:"area"`
	Year     int    `json:"year"`
	Model    string `json:"model"`
	Index    int    `json:"index"`
	Base     string `json:"base"`
	Key      string `json:"key"`
	Question string `json:"question"`
	// Alternatives and DerivedKey are the derived multiple-choice options
	// (A–E) and the letter the model marked as correct; Answer is that
	// option's text.
	Alternatives []string `json:"alternatives,omitempty"`
	DerivedKey   string   `json:"derivedKey,omitempty"`
	Answer       string   `json:"answer"`
}

// Labelled is a derived question with its final questao_valida label.
type Labelled struct {
	Item
	Valid      bool `json:"questaoValida"`
	Adjudicate bool `json:"adjudicated"`
	Synthetic  bool `json:"synthetic"`
}
