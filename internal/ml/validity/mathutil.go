package validity

import "math"

func ln1p(x float64) float64 { return math.Log1p(x) }

func sigmoid(z float64) float64 {
	if z >= 0 {
		return 1 / (1 + math.Exp(-z))
	}
	e := math.Exp(z)
	return e / (1 + e)
}
