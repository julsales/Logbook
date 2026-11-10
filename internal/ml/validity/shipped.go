package validity

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
)

//go:embed model
var shipped embed.FS

// Shipped loads the classifier bundled with the build (model/validity-model.json).
// It returns nil, nil when none is shipped, which leaves the filter Unfiltered.
func Shipped() (*Classifier, error) {
	data, err := shipped.ReadFile("model/validity-model.json")
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	c, err := LoadClassifier(data)
	if err != nil {
		return nil, fmt.Errorf("shipped classifier: %w", err)
	}
	return &c, nil
}
