package validity

// Example is one labelled derived question as a feature vector.
type Example struct {
	ItemID   string    `json:"itemId"`
	BaseID   string    `json:"baseId"`
	Split    string    `json:"split"`
	Area     string    `json:"area"`
	Model    string    `json:"model"`
	Features []float64 `json:"features"`
	Invalid  bool      `json:"invalid"`
}
