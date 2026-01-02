package benchmarks

import (
	"math/rand"
	"sort"
)

// FibonacciRecursive 遞迴計算 Fibonacci
func FibonacciRecursive(n int) int {
	if n <= 1 {
		return n
	}
	return FibonacciRecursive(n-1) + FibonacciRecursive(n-2)
}

// FibonacciIterative 迭代計算 Fibonacci
func FibonacciIterative(n int) int {
	if n <= 1 {
		return n
	}
	a, b := 0, 1
	for i := 2; i <= n; i++ {
		a, b = b, a+b
	}
	return b
}

// QuickSort 快速排序
func QuickSort(arr []int) []int {
	if len(arr) < 2 {
		return arr
	}

	result := make([]int, len(arr))
	copy(result, arr)
	sort.Ints(result)
	return result
}

// SieveOfEratosthenes 質數篩選
func SieveOfEratosthenes(n int) []int {
	sieve := make([]bool, n+1)
	for i := range sieve {
		sieve[i] = true
	}

	for i := 2; i*i <= n; i++ {
		if sieve[i] {
			for j := i * i; j <= n; j += i {
				sieve[j] = false
			}
		}
	}

	primes := make([]int, 0)
	for i := 2; i <= n; i++ {
		if sieve[i] {
			primes = append(primes, i)
		}
	}
	return primes
}

// MatrixMultiply 矩陣乘法
func MatrixMultiply(a, b [][]int) [][]int {
	n := len(a)
	result := make([][]int, n)
	for i := range result {
		result[i] = make([]int, n)
	}

	for i := 0; i < n; i++ {
		for j := 0; j < n; j++ {
			sum := 0
			for k := 0; k < n; k++ {
				sum += a[i][k] * b[k][j]
			}
			result[i][j] = sum
		}
	}
	return result
}

// GenerateRandomArray 產生隨機陣列
func GenerateRandomArray(size int) []int {
	arr := make([]int, size)
	for i := range arr {
		arr[i] = rand.Intn(1000000)
	}
	return arr
}

// GenerateRandomMatrix 產生隨機矩陣
func GenerateRandomMatrix(size int) [][]int {
	matrix := make([][]int, size)
	for i := range matrix {
		matrix[i] = make([]int, size)
		for j := range matrix[i] {
			matrix[i][j] = rand.Intn(100)
		}
	}
	return matrix
}
