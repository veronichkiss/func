package main

type Matrix [][]float64

func (m Matrix) Add(other Matrix) Matrix {
	size := len(m)
	result := make(Matrix, size)
	for i := 0; i < size; i++ {
		result[i] = make([]float64, size)
		for j := 0; j < size; j++ {
			result[i][j] = m[i][j] + other[i][j]
		}
	}
	return result
}

func (m Matrix) MultiplyByScalar(scalar float64) Matrix {
	size := len(m)
	result := make(Matrix, size)
	for i := 0; i < size; i++ {
		result[i] = make([]float64, size)
		for j := 0; j < size; j++ {
			result[i][j] = m[i][j] * scalar
		}
	}
	return result
}

func (m Matrix) Multiply(other Matrix) Matrix {
	size := len(m)
	result := make(Matrix, size)
	for i := 0; i < size; i++ {
		result[i] = make([]float64, size)
		for j := 0; j < size; j++ {
			sum := 0.0
			for k := 0; k < size; k++ {
				sum += m[i][k] * other[k][j]
			}
			result[i][j] = sum
		}
	}
	return result
}
