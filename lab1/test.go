package main

import (
	"fmt"
	"math"
)

func printMatrix(name string, a [][]float64) {
	if name != "" {
		fmt.Println(name)
	}
	for _, row := range a {
		for _, v := range row {
			fmt.Printf("%12.6f ", v)
		}
		fmt.Println()
	}
	fmt.Println()
}

func printVector(name string, b []float64) {
	if name != "" {
		fmt.Println(name)
	}
	for _, v := range b {
		fmt.Printf("%12.6f\n", v)
	}
	fmt.Println()
}

func copyMatrix(a [][]float64) [][]float64 {
	n := len(a)
	m := make([][]float64, n)
	for i := range a {
		m[i] = make([]float64, len(a[i]))
		copy(m[i], a[i])
	}
	return m
}

func copyVector(b []float64) []float64 {
	v := make([]float64, len(b))
	copy(v, b)
	return v
}

// Метод Гаусса (схема единственного деления)
func gauss(a [][]float64, b []float64) []float64 {
	n := len(a)
	m := copyMatrix(a)
	v := copyVector(b)

	fmt.Println("Решение методом Гаусса.")

	for step := 0; step < n; step++ {
		pivot := m[step][step]
		if math.Abs(pivot) < 1e-15 {
			panic("Нулевой ведущий элемент")
		}

		for j := step; j < n; j++ {
			m[step][j] /= pivot
		}
		v[step] /= pivot

		for i := 0; i < n; i++ {
			if i == step {
				continue
			}
			factor := m[i][step]
			for j := step; j < n; j++ {
				m[i][j] -= factor * m[step][j]
			}
			v[i] -= factor * v[step]
		}
	}

	return v
}

func isSymmetric(a [][]float64) bool {
	n := len(a)
	for i := 0; i < n; i++ {
		for j := 0; j < i; j++ {
			x, y := a[i][j], a[j][i]
			if math.Abs(x-y) > 1e-12*math.Max(math.Abs(x), math.Max(math.Abs(y), 1.0)) {
				return false
			}
		}
	}
	return true
}

func transpose(a [][]float64) [][]float64 {
	n := len(a)
	m := len(a[0])
	t := make([][]float64, m)
	for i := range t {
		t[i] = make([]float64, n)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			t[j][i] = a[i][j]
		}
	}
	return t
}

func matMul(a, b [][]float64) [][]float64 {
	n := len(a)
	m := len(b[0])
	p := len(b)
	c := make([][]float64, n)
	for i := range c {
		c[i] = make([]float64, m)
	}
	for i := 0; i < n; i++ {
		for j := 0; j < m; j++ {
			sum := 0.0
			for k := 0; k < p; k++ {
				sum += a[i][k] * b[k][j]
			}
			c[i][j] = sum
		}
	}
	return c
}

func matVecMul(a [][]float64, b []float64) []float64 {
	n := len(a)
	c := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < len(b); j++ {
			sum += a[i][j] * b[j]
		}
		c[i] = sum
	}
	return c
}

// Метод Холецкого
func cholesky(a [][]float64, b []float64) []float64 {
	n := len(a)

	fmt.Println("Решение методом Холецкого.")

	if !isSymmetric(a) {
		fmt.Println("Изначальная матрица не симметрична, преобразуем...")
		at := transpose(a)
		a = matMul(at, a)
		b = matVecMul(at, b)
	}

	L := make([][]float64, n)
	for i := range L {
		L[i] = make([]float64, n)
	}

	for i := 0; i < n; i++ {
		for j := 0; j <= i; j++ {
			sum := 0.0
			for k := 0; k < j; k++ {
				sum += L[i][k] * L[j][k]
			}
			if i == j {
				val := a[i][i] - sum
				if val < 0 {
					panic("Матрица не является положительно определённой")
				}
				L[i][j] = math.Sqrt(val)
			} else {
				L[i][j] = (a[i][j] - sum) / L[j][j]
			}
		}
	}

	fmt.Println("Получена матрица L:")
	printMatrix("", L)

	// Решение Ly = b
	y := make([]float64, n)
	for i := 0; i < n; i++ {
		sum := 0.0
		for j := 0; j < i; j++ {
			sum += y[j] * L[i][j]
		}
		y[i] = (b[i] - sum) / L[i][i]
	}

	fmt.Println("Получен вектор y:")
	printVector("", y)

	// Решение L^T x = y
	x := make([]float64, n)
	for i := n - 1; i >= 0; i-- {
		sum := 0.0
		for j := i + 1; j < n; j++ {
			sum += x[j] * L[j][i]
		}
		x[i] = (y[i] - sum) / L[i][i]
	}

	fmt.Println("Получен вектор x:")
	printVector("", x)

	return x
}

func main() {
	fmt.Println(">>> ЗАПУЩЕН MAIN.GO <<<")
	// Вариант 21 (ПРАВИЛЬНЫЕ данные)
	A := [][]float64{
		{4.56, 4.20, 3.78},
		{3.21, 2.73, 2.25},
		{4.58, 4.04, 3.52},
	}
	b := []float64{61.86, 42.98, 61.67}

	fmt.Println("Вариант 21")
	printMatrix("Матрица A:", A)
	printVector("Вектор свободных членов b:", b)

	// Метод Гаусса
	xGauss := gauss(A, b)
	fmt.Println("Решения по методу Гаусса:")
	for i, v := range xGauss {
		fmt.Printf("x%d = %.10f\n", i+1, v)
	}
	fmt.Println()

	// Метод Холецкого
	xChol := cholesky(A, b)
	fmt.Println("Решения по методу Холецкого:")
	for i, v := range xChol {
		fmt.Printf("x%d = %.10f\n", i+1, v)
	}
}
