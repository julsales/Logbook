package validity

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Classifier is the trained questao_valida filter. It is trained in
// Logbook-ML (src/enem/treino.py) and exported in this JSON shape; the app
// only runs it. Exactly one model field is set.
//
// FeatureNames is the model's own list of inputs, in the order it was trained
// on. The app knows the embedding features (FeatureNames, package variable) and
// the lexical features (LexicalNames) by name and builds the vector the model
// asks for, so a model that uses only the embeddings and one that adds the
// lexical features both load. A name this build does not know is refused,
// because that model was trained for a newer app.
type Classifier struct {
	Family       string    `json:"family"`
	Params       string    `json:"params"`
	Threshold    float64   `json:"threshold"`
	FeatureNames []string  `json:"featureNames"`
	Logistic     *Logistic `json:"logistic,omitempty"`
	KNN          *KNN      `json:"knn,omitempty"`
	Tree         *Tree     `json:"tree,omitempty"`
	Forest       *Forest   `json:"forest,omitempty"`
	Boosting     *Boosting `json:"boosting,omitempty"`
}

// featureColumns maps every feature this build computes to its column in the
// full vector: the embedding features, then the lexical ones.
var featureColumns = func() map[string]int {
	columns := map[string]int{}
	for i, name := range slices.Concat(FeatureNames, LexicalNames) {
		columns[name] = i
	}
	return columns
}()

// LoadClassifier decodes an exported classifier and checks it is usable.
func LoadClassifier(data []byte) (Classifier, error) {
	var c Classifier
	if err := json.Unmarshal(data, &c); err != nil {
		return Classifier{}, err
	}
	if c.model() == nil {
		return Classifier{}, fmt.Errorf("classifier has no model")
	}
	if err := c.checkFeatures(); err != nil {
		return Classifier{}, err
	}
	if err := c.validate(len(c.FeatureNames)); err != nil {
		return Classifier{}, err
	}
	return c, nil
}

func (c Classifier) checkFeatures() error {
	if len(c.FeatureNames) == 0 {
		return fmt.Errorf("classifier lists no features")
	}
	seen := map[string]bool{}
	for _, name := range c.FeatureNames {
		if _, known := featureColumns[name]; !known {
			return fmt.Errorf("classifier uses feature %q, which this build does not compute; the model was trained for a newer app", name)
		}
		if seen[name] {
			return fmt.Errorf("classifier lists feature %q twice", name)
		}
		seen[name] = true
	}
	return nil
}

// NeedsLexical reports whether the model reads any lexical feature, which
// means scoring a pair needs its alternatives and key.
func (c Classifier) NeedsLexical() bool {
	for _, name := range c.FeatureNames {
		if featureColumns[name] >= len(FeatureNames) {
			return true
		}
	}
	return false
}

// vector picks the model's features, by name and in its order, out of the
// full vector (embedding features, then lexical ones).
func (c Classifier) vector(full []float64) []float64 {
	x := make([]float64, len(c.FeatureNames))
	for i, name := range c.FeatureNames {
		x[i] = full[featureColumns[name]]
	}
	return x
}

// ID names the classifier as stored with each verdict ("family params").
func (c Classifier) ID() string { return c.Family + " " + c.Params }

func (c Classifier) model() Model {
	switch {
	case c.Logistic != nil:
		return c.Logistic
	case c.KNN != nil:
		return c.KNN
	case c.Tree != nil:
		return c.Tree
	case c.Forest != nil:
		return c.Forest
	case c.Boosting != nil:
		return c.Boosting
	default:
		return nil
	}
}

// Proba returns P(invalid) for one feature vector.
func (c Classifier) Proba(features []float64) float64 { return c.model().Proba(features) }

// Invalid reports whether a derived question should be discarded, with P(invalid).
func (c Classifier) Invalid(features []float64) (bool, float64) {
	p := c.Proba(features)
	return p >= c.Threshold, p
}
