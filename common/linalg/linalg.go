// Package linalg holds small dense linear-algebra helpers.
package linalg

import (
	"errors"
	"math"
)

// Invert returns the inverse of the square matrix a by Gauss-Jordan elimination
// with partial pivoting. a is not modified.
func Invert(a [][]float64) ([][]float64, error) {
	n := len(a)
	m := make([][]float64, n)
	for i := range a {
		m[i] = make([]float64, 2*n)
		copy(m[i], a[i])
		m[i][n+i] = 1
	}
	for col := 0; col < n; col++ {
		piv := col
		for r := col + 1; r < n; r++ {
			if math.Abs(m[r][col]) > math.Abs(m[piv][col]) {
				piv = r
			}
		}
		if math.Abs(m[piv][col]) < 1e-12 {
			return nil, errors.New("singular matrix")
		}
		m[col], m[piv] = m[piv], m[col]
		d := m[col][col]
		for j := range m[col] {
			m[col][j] /= d
		}
		for r := 0; r < n; r++ {
			if r == col || m[r][col] == 0 {
				continue
			}
			f := m[r][col]
			for j := range m[r] {
				m[r][j] -= f * m[col][j]
			}
		}
	}
	inv := make([][]float64, n)
	for i := range m {
		inv[i] = m[i][n:]
	}
	return inv, nil
}
