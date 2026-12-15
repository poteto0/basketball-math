package linalg

import (
	"math"
	"testing"
)

func TestInvert(t *testing.T) {
	a := [][]float64{{4, 7, 2}, {3, 6, 1}, {2, 5, 3}}
	inv, err := Invert(a)
	if err != nil {
		t.Fatal(err)
	}
	for i := range a {
		for j := range a {
			s := 0.0
			for k := range a {
				s += a[i][k] * inv[k][j]
			}
			want := 0.0
			if i == j {
				want = 1
			}
			if math.Abs(s-want) > 1e-9 {
				t.Fatalf("A*inv(A)[%d][%d] = %v", i, j, s)
			}
		}
	}
}

func TestInvertSingular(t *testing.T) {
	if _, err := Invert([][]float64{{1, 2}, {2, 4}}); err == nil {
		t.Fatal("expected error for singular matrix")
	}
}
