package benchmark

import java.io.File
import upickle.default._

case class Result(name: String, ms: Double) derives ReadWriter

@main def run(): Unit =
  var results = List.empty[Result]

  println("=== Scala Benchmark 開始 ===")

  // CPU 密集型測試
  println("\n[計算密集型測試]")

  // Fibonacci 遞迴
  var r = Timer.measure("Fibonacci遞迴(40)") {
    CpuIntensive.fibonacciRecursive(40)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("fibonacci_recursive", r.milliseconds)

  // Fibonacci 迭代
  r = Timer.measure("Fibonacci迭代(1000000)") {
    var i = 0
    while i < 1000 do
      CpuIntensive.fibonacciIterative(1000000)
      i += 1
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("fibonacci_iterative", r.milliseconds)

  // 快速排序
  val arr = CpuIntensive.generateRandomArray(1000000)
  r = Timer.measure("快速排序(1M)") {
    CpuIntensive.quickSort(arr)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("quicksort", r.milliseconds)

  // 質數篩選
  r = Timer.measure("質數篩選(1000000)") {
    CpuIntensive.sieveOfEratosthenes(1000000)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("prime_sieve", r.milliseconds)

  // 矩陣乘法
  val matA = CpuIntensive.generateRandomMatrix(300)
  val matB = CpuIntensive.generateRandomMatrix(300)
  r = Timer.measure("矩陣乘法(300x300)") {
    CpuIntensive.matrixMultiply(matA, matB)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("matrix_multiply", r.milliseconds)

  // I/O 密集型測試
  println("\n[I/O 密集型測試]")

  val testFile = "/tmp/scala_benchmark_test.txt"

  // 檔案寫入
  r = Timer.measure("檔案寫入(100000行)") {
    IoIntensive.writeFile(testFile, 100000)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("file_write", r.milliseconds)

  // 檔案讀取
  r = Timer.measure("檔案讀取") {
    IoIntensive.readFile(testFile)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("file_read", r.milliseconds)

  // 清理測試檔案
  new File(testFile).delete()

  // JSON 序列化
  val testData = IoIntensive.generateTestData(100000)
  var jsonData = ""
  r = Timer.measure("JSON序列化(100000筆)") {
    jsonData = IoIntensive.jsonSerialize(testData)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("json_serialize", r.milliseconds)

  // JSON 反序列化
  r = Timer.measure("JSON反序列化") {
    IoIntensive.jsonDeserialize(jsonData)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("json_deserialize", r.milliseconds)

  // 並行處理測試
  println("\n[並行處理測試]")

  // Future 產生
  r = Timer.measure("Future產生(100000)") {
    Concurrent.spawnFutures(100000)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("goroutine_spawn", r.milliseconds)

  // Channel 通訊 (使用 BlockingQueue 模擬)
  r = Timer.measure("Channel通訊(1000000)") {
    Concurrent.channelCommunication(1000000)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("channel_comm", r.milliseconds)

  // Worker Pool
  r = Timer.measure("WorkerPool(10w,10000j)") {
    Concurrent.workerPool(10, 10000)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("worker_pool", r.milliseconds)

  // 並行求和
  val largeArr = CpuIntensive.generateRandomArray(10000000)
  r = Timer.measure("並行求和(10M,8核)") {
    Concurrent.parallelSum(largeArr, 8)
  }
  println(f"  ${r.name}: ${r.milliseconds}%.2f ms")
  results = results :+ Result("parallel_sum", r.milliseconds)

  println("\n=== Scala Benchmark 完成 ===")

  // 輸出 JSON 結果
  println("\n__JSON_RESULTS__")
  println(write(results))
