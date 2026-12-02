// Package mathutils предоставляет математические утилиты.
package mathutils

// Factorial вычисляет факториал числа n (n!).
// Для n < 0 возвращает 0.
// 0! = 1, 1! = 1, 5! = 120.
func Factorial(n int) int {
	if n < 0 {
		return 0
	}
	result := 1
	for i := 2; i <= n; i++ {
		result *= i
	}
	return result
}
