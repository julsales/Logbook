package validity

import "sort"

// Model estimates P(invalid) for a feature vector. The parameters come from
// the training in Logbook-ML; these types only run them, with the same
// arithmetic scikit-learn uses, so the app scores like the trained model.
type Model interface {
	Proba(x []float64) float64
}

// Scaler standardizes features (scikit-learn StandardScaler: mean_ and scale_).
type Scaler struct {
	Mean  []float64 `json:"mean"`
	Scale []float64 `json:"scale"`
}

func (s Scaler) apply(x []float64) []float64 {
	out := make([]float64, len(x))
	for j := range x {
		out[j] = (x[j] - s.Mean[j]) / s.Scale[j]
	}
	return out
}

// Logistic is logistic regression on standardized features.
type Logistic struct {
	Scaler  Scaler    `json:"scaler"`
	Weights []float64 `json:"weights"`
	Bias    float64   `json:"bias"`
}

func (m *Logistic) raw(z []float64) float64 {
	sum := m.Bias
	for j, w := range m.Weights {
		sum += w * z[j]
	}
	return sigmoid(sum)
}

func (m *Logistic) Proba(x []float64) float64 { return m.raw(m.Scaler.apply(x)) }

// KNN predicts the share of invalid examples among the K nearest training
// examples in standardized Euclidean space.
type KNN struct {
	K      int         `json:"k"`
	Scaler Scaler      `json:"scaler"`
	Points [][]float64 `json:"points"`
	Labels []bool      `json:"labels"`
}

func (m *KNN) Proba(x []float64) float64 {
	z := m.Scaler.apply(x)
	type neighbour struct {
		dist    float64
		index   int
		invalid bool
	}
	ns := make([]neighbour, len(m.Points))
	for i, p := range m.Points {
		sum := 0.0
		for j := range p {
			sum += (p[j] - z[j]) * (p[j] - z[j])
		}
		ns[i] = neighbour{dist: sum, index: i, invalid: m.Labels[i]}
	}
	sort.Slice(ns, func(a, b int) bool {
		if ns[a].dist == ns[b].dist {
			return ns[a].index < ns[b].index
		}
		return ns[a].dist < ns[b].dist
	})
	k := min(m.K, len(ns))
	invalid := 0
	for _, n := range ns[:k] {
		if n.invalid {
			invalid++
		}
	}
	return float64(invalid) / float64(k)
}

// Tree is a CART decision tree; a leaf holds the share of invalid training examples.
type Tree struct {
	MaxDepth int       `json:"maxDepth"`
	MinLeaf  int       `json:"minLeaf"`
	Root     *TreeNode `json:"root"`
}

// TreeNode is a split (Feature/Threshold with children) or a leaf (Proba).
type TreeNode struct {
	Feature   int       `json:"feature"`
	Threshold float64   `json:"threshold"`
	Left      *TreeNode `json:"left,omitempty"`
	Right     *TreeNode `json:"right,omitempty"`
	Proba     float64   `json:"proba"`
}

func (m *Tree) Proba(x []float64) float64 {
	node := m.Root
	for node != nil && node.Left != nil {
		// scikit-learn compares the feature as float32; so does the app, to
		// take the same branch as the trained tree.
		if float64(float32(x[node.Feature])) <= node.Threshold {
			node = node.Left
		} else {
			node = node.Right
		}
	}
	if node == nil {
		return 0
	}
	return node.Proba
}

// Forest is a random forest: P(invalid) is the mean over its trees, as in
// scikit-learn's RandomForestClassifier.predict_proba.
type Forest struct {
	Trees []*TreeNode `json:"trees"`
}

func (m *Forest) Proba(x []float64) float64 {
	if len(m.Trees) == 0 {
		return 0
	}
	sum := 0.0
	for _, root := range m.Trees {
		sum += (&Tree{Root: root}).Proba(x)
	}
	return sum / float64(len(m.Trees))
}

// Boosting is a gradient-boosted ensemble (LightGBM or XGBoost): P(invalid) is
// the sigmoid of the bias plus the value of the leaf each tree reaches. The
// learning rate is already inside the leaf values.
type Boosting struct {
	Trees []*BoostNode `json:"trees"`
	Bias  float64      `json:"bias"`
}

// BoostNode is a split or, without children, a leaf holding Value. A split
// sends a row left when feature <= Threshold (LightGBM, compared as float64)
// or, with Strict, when float32(feature) < float32(Threshold) (XGBoost).
type BoostNode struct {
	Feature   int        `json:"feature"`
	Threshold float64    `json:"threshold"`
	Strict    bool       `json:"strict"`
	Left      *BoostNode `json:"left,omitempty"`
	Right     *BoostNode `json:"right,omitempty"`
	Value     float64    `json:"value"`
}

func (n *BoostNode) leaf(x []float64) float64 {
	for n.Left != nil {
		var left bool
		if n.Strict {
			left = float32(x[n.Feature]) < float32(n.Threshold)
		} else {
			left = x[n.Feature] <= n.Threshold
		}
		if left {
			n = n.Left
		} else {
			n = n.Right
		}
	}
	return n.Value
}

func (m *Boosting) Proba(x []float64) float64 {
	sum := m.Bias
	for _, tree := range m.Trees {
		sum += tree.leaf(x)
	}
	return sigmoid(sum)
}
