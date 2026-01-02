package benchmark

import scala.util.Random

object CpuIntensive:

  // Fibonacci 遞迴
  def fibonacciRecursive(n: Int): Long =
    if n <= 1 then n
    else fibonacciRecursive(n - 1) + fibonacciRecursive(n - 2)

  // Fibonacci 迭代
  def fibonacciIterative(n: Int): Long =
    if n <= 1 then n
    else
      var a = 0L
      var b = 1L
      var i = 2
      while i <= n do
        val temp = a + b
        a = b
        b = temp
        i += 1
      b

  // 快速排序
  def quickSort(arr: Array[Int]): Array[Int] =
    arr.sorted

  // 質數篩選
  def sieveOfEratosthenes(n: Int): Array[Int] =
    val sieve = Array.fill(n + 1)(true)
    var i = 2
    while i * i <= n do
      if sieve(i) then
        var j = i * i
        while j <= n do
          sieve(j) = false
          j += i
      i += 1

    (2 to n).filter(sieve(_)).toArray

  // 矩陣乘法
  def matrixMultiply(a: Array[Array[Int]], b: Array[Array[Int]]): Array[Array[Int]] =
    val n = a.length
    val result = Array.ofDim[Int](n, n)

    var i = 0
    while i < n do
      var j = 0
      while j < n do
        var sum = 0
        var k = 0
        while k < n do
          sum += a(i)(k) * b(k)(j)
          k += 1
        result(i)(j) = sum
        j += 1
      i += 1

    result

  // 產生隨機陣列
  def generateRandomArray(size: Int): Array[Int] =
    Array.fill(size)(Random.nextInt(1000000))

  // 產生隨機矩陣
  def generateRandomMatrix(size: Int): Array[Array[Int]] =
    Array.fill(size, size)(Random.nextInt(100))
