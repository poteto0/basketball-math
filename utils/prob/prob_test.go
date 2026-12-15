package prob

import (
	"math"
	"math/rand/v2"
	"testing"
)

func TestSampleFrequencies(t *testing.T) {
	row := []float64{0.2, 0, 0.5, 0.3}
	rng := rand.New(rand.NewPCG(1, 2))
	var n [4]float64
	const draws = 100000
	for range draws {
		n[Sample(row, rng)]++
	}
	for i, p := range row {
		if math.Abs(n[i]/draws-p) > 0.01 {
			t.Errorf("index %d: frequency %.3f, want %.3f", i, n[i]/draws, p)
		}
	}
}

func TestEntropy(t *testing.T) {
	if h := Entropy([]float64{0.25, 0.25, 0.25, 0.25}); math.Abs(h-2) > 1e-12 {
		t.Fatalf("uniform over 4: %v bits, want 2", h)
	}
}
