package validity

import (
	"encoding/json"
	"fmt"
	"slices"
)

// Classifier is the trained questao_valida filter. It is trained in
// Logbook-ML (src/enem/treino.py) and exported in this JSON shape; the app
// only runs it. Exactly one model field is set.
type Classifier struct {
	Family       string    `json:"family"`
	Params       string    `json:"params"`
	Threshold    float64   `json:"threshold"`
	FeatureNames []string  `json:"featureNames"`
	Logistic     *Logistic `json:"logistic,omitempty"`
	KNN          *KNN      `json:"knn,omitempty"`
	Tree         *Tree     `json:"tree,omitempty"`
	Forest       *Forest   `json:"forest,omitempty"`
}

// LoadClassifier decodes an exported classifier and checks it is usable.
func LoadClassifier(data []byte) (Classifier, error) {
	var c Classifier
	if err := json.Unmarshal(data, &c); err != nil {
		return Classifier{}, err
	}
	if c.model() == nil {
		return Classifier{}, fmt.Errorf("classifier has no model")
	}
	if !slices.Equal(c.FeatureNames, FeatureNames) {
		return Classifier{}, fmt.Errorf("classifier expects features %v, this build computes %v", c.FeatureNames, FeatureNames)
	}
	if err := c.validate(len(FeatureNames)); err != nil {
		return Classifier{}, err
	}
	return c, nil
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
