package benchmarks

import (
	"sync"
)

// SpawnGoroutines 建立大量 goroutine
func SpawnGoroutines(count int) {
	var wg sync.WaitGroup
	wg.Add(count)

	for i := 0; i < count; i++ {
		go func(n int) {
			defer wg.Done()
			// 簡單的計算工作
			sum := 0
			for j := 0; j < 1000; j++ {
				sum += j
			}
			_ = sum
		}(i)
	}

	wg.Wait()
}

// ChannelCommunication 通道通訊測試
func ChannelCommunication(messages int) {
	ch := make(chan int, 100)
	done := make(chan bool)

	// 生產者
	go func() {
		for i := 0; i < messages; i++ {
			ch <- i
		}
		close(ch)
	}()

	// 消費者
	go func() {
		sum := 0
		for v := range ch {
			sum += v
		}
		done <- true
	}()

	<-done
}

// WorkerPool 工作池模式
func WorkerPool(workers, jobs int) {
	jobsChan := make(chan int, jobs)
	results := make(chan int, jobs)

	// 啟動 workers
	for w := 0; w < workers; w++ {
		go func() {
			for j := range jobsChan {
				// 模擬工作
				result := 0
				for i := 0; i < 1000; i++ {
					result += i * j
				}
				results <- result
			}
		}()
	}

	// 發送工作
	for j := 0; j < jobs; j++ {
		jobsChan <- j
	}
	close(jobsChan)

	// 收集結果
	for i := 0; i < jobs; i++ {
		<-results
	}
}

// ParallelSum 並行求和
func ParallelSum(arr []int, goroutines int) int {
	n := len(arr)
	chunkSize := n / goroutines
	results := make(chan int, goroutines)

	for i := 0; i < goroutines; i++ {
		start := i * chunkSize
		end := start + chunkSize
		if i == goroutines-1 {
			end = n
		}

		go func(slice []int) {
			sum := 0
			for _, v := range slice {
				sum += v
			}
			results <- sum
		}(arr[start:end])
	}

	total := 0
	for i := 0; i < goroutines; i++ {
		total += <-results
	}
	return total
}
