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
// the lexical features (LexicalNames) and the judge features (JudgeNames) by
// name and builds the vector the model asks for, so a model that uses only the
// embeddings and one that adds the other features both load. A name this build does not know is refused,
// because that model was trained for a newer app.
type Classifier struct {
	Family       string   `json:"family"`
	Params       string   `json:"params"`
	Threshold    float64  `json:"threshold"`
	FeatureNames []string `json:"featureNames"`
	// Judge says which local judge the judge features were trained with; set
	// exactly when the model reads them.
	Judge    *JudgeSpec `json:"juiz,omitempty"`
	Logistic *Logistic  `json:"logistic,omitempty"`
	KNN      *KNN       `json:"knn,omitempty"`
	Tree     *Tree      `json:"tree,omitempty"`
	Forest   *Forest    `json:"forest,omitempty"`
	Boosting *Boosting  `json:"boosting,omitempty"`
}

// JudgeSpec is the "juiz" block Logbook-ML writes in the exported model.
type JudgeSpec struct {
	Name   string `json:"nome"`
	Ollama string `json:"ollama"`
	Prompt string `json:"prompt"` // first 12 hex of the SHA-256 of the judge instructions
	// Reasoning says whether the training verdicts were produced with the
	// judge reasoning; nil when the model does not say.
	Reasoning *bool `json:"raciocinio,omitempty"`
	// Blind says whether the training verdicts used the blind prompt without
	// showing the generator's answer key.
	Blind  bool     `json:"cego,omitempty"`
	Fields []string `json:"campos,omitempty"`
}

// JudgeNames are the features this build computes from the verdict of a local
// judge (internal/ml/judge), named by Logbook-ML src/enem/atributos_juiz.py.
// They do not carry the judge, so any paired judge fills them.
var JudgeNames = []string{
	"juiz_consistente_gabarito", "juiz_mesmo_conteudo", "juiz_independente", "juiz_resposta_unica",
	"juiz_concorda_comando", "juiz_mantem_area", "juiz_copia_texto", "juiz_qualidade",
	"juiz_n_corretas", "juiz_chave_correta", "juiz_sem_veredito",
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
	if c.NeedsJudge() && (c.Judge == nil || c.Judge.Ollama == "") {
		return Classifier{}, fmt.Errorf(`classifier reads judge features but has no "juiz" block naming the judge`)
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
		if _, known := featureColumns[name]; !known && !slices.Contains(JudgeNames, name) {
			return fmt.Errorf("classifier uses feature %q, which this build does not compute; the model was trained for a newer app", name)
		}
		if seen[name] {
			return fmt.Errorf("classifier lists feature %q twice", name)
		}
		seen[name] = true
	}
	return nil
}

// NeedsEmbeddings reports whether the model reads any embedding feature.
func (c Classifier) NeedsEmbeddings() bool {
	for _, name := range c.FeatureNames {
		if col, ok := featureColumns[name]; ok && col < len(FeatureNames) {
			return true
		}
	}
	return false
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

// NeedsJudge reports whether the model reads any judge feature, which means
// scoring a pair needs the verdict of a local judge model.
func (c Classifier) NeedsJudge() bool {
	return slices.ContainsFunc(c.FeatureNames, func(name string) bool { return slices.Contains(JudgeNames, name) })
}

// judgedAll reports whether judged holds every judge feature the model reads.
func (c Classifier) judgedAll(judged map[string]float64) bool {
	for _, name := range c.FeatureNames {
		if _, ok := judged[name]; !ok && slices.Contains(JudgeNames, name) {
			return false
		}
	}
	return true
}

// vector picks the model's features, by name and in its order, out of the
// full vector (embedding features, then lexical ones) and the judge features.
func (c Classifier) vector(full []float64, judged map[string]float64) []float64 {
	x := make([]float64, len(c.FeatureNames))
	for i, name := range c.FeatureNames {
		if column, ok := featureColumns[name]; ok {
			x[i] = full[column]
		} else {
			x[i] = judged[name]
		}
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
