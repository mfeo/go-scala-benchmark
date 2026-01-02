package main

import (
	"benchmark/benchmarks"
	"benchmark/utils"
	"encoding/json"
	"fmt"
	"os"
)

type Result struct {
	Name string  `json:"name"`
	Ms   float64 `json:"ms"`
}

func main() {
	results := []Result{}

	fmt.Println("=== Go Benchmark 開始 ===")

	// CPU 密集型測試
	fmt.Println("\n[計算密集型測試]")

	// Fibonacci 遞迴
	r := utils.Measure("Fibonacci遞迴(40)", func() {
		benchmarks.FibonacciRecursive(40)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "fibonacci_recursive", Ms: r.Milliseconds()})

	// Fibonacci 迭代
	r = utils.Measure("Fibonacci迭代(1000000)", func() {
		for i := 0; i < 1000; i++ {
			benchmarks.FibonacciIterative(1000000)
		}
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "fibonacci_iterative", Ms: r.Milliseconds()})

	// 快速排序
	arr := benchmarks.GenerateRandomArray(1000000)
	r = utils.Measure("快速排序(1M)", func() {
		benchmarks.QuickSort(arr)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "quicksort", Ms: r.Milliseconds()})

	// 質數篩選
	r = utils.Measure("質數篩選(1000000)", func() {
		benchmarks.SieveOfEratosthenes(1000000)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "prime_sieve", Ms: r.Milliseconds()})

	// 矩陣乘法
	matA := benchmarks.GenerateRandomMatrix(300)
	matB := benchmarks.GenerateRandomMatrix(300)
	r = utils.Measure("矩陣乘法(300x300)", func() {
		benchmarks.MatrixMultiply(matA, matB)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "matrix_multiply", Ms: r.Milliseconds()})

	// I/O 密集型測試
	fmt.Println("\n[I/O 密集型測試]")

	testFile := "/tmp/go_benchmark_test.txt"

	// 檔案寫入
	r = utils.Measure("檔案寫入(100000行)", func() {
		benchmarks.WriteFile(testFile, 100000)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "file_write", Ms: r.Milliseconds()})

	// 檔案讀取
	r = utils.Measure("檔案讀取", func() {
		benchmarks.ReadFile(testFile)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "file_read", Ms: r.Milliseconds()})

	// 清理測試檔案
	os.Remove(testFile)

	// JSON 序列化
	testData := benchmarks.GenerateTestData(100000)
	var jsonData []byte
	r = utils.Measure("JSON序列化(100000筆)", func() {
		jsonData, _ = benchmarks.JSONSerialize(testData)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "json_serialize", Ms: r.Milliseconds()})

	// JSON 反序列化
	r = utils.Measure("JSON反序列化", func() {
		benchmarks.JSONDeserialize(jsonData)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "json_deserialize", Ms: r.Milliseconds()})

	// 並行處理測試
	fmt.Println("\n[並行處理測試]")

	// Goroutine 產生
	r = utils.Measure("Goroutine產生(100000)", func() {
		benchmarks.SpawnGoroutines(100000)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "goroutine_spawn", Ms: r.Milliseconds()})

	// Channel 通訊
	r = utils.Measure("Channel通訊(1000000)", func() {
		benchmarks.ChannelCommunication(1000000)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "channel_comm", Ms: r.Milliseconds()})

	// Worker Pool
	r = utils.Measure("WorkerPool(10w,10000j)", func() {
		benchmarks.WorkerPool(10, 10000)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "worker_pool", Ms: r.Milliseconds()})

	// 並行求和
	largeArr := benchmarks.GenerateRandomArray(10000000)
	r = utils.Measure("並行求和(10M,8核)", func() {
		benchmarks.ParallelSum(largeArr, 8)
	})
	fmt.Printf("  %s: %.2f ms\n", r.Name, r.Milliseconds())
	results = append(results, Result{Name: "parallel_sum", Ms: r.Milliseconds()})

	fmt.Println("\n=== Go Benchmark 完成 ===")

	// 輸出 JSON 結果
	jsonOutput, _ := json.Marshal(results)
	fmt.Println("\n__JSON_RESULTS__")
	fmt.Println(string(jsonOutput))
}
