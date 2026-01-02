package benchmark

import scala.concurrent._
import scala.concurrent.duration._
import scala.concurrent.ExecutionContext.Implicits.global
import java.util.concurrent.{Executors, CountDownLatch}

object Concurrent:

  // 建立大量 Future
  def spawnFutures(count: Int): Unit =
    val futures = (0 until count).map { n =>
      Future {
        var sum = 0
        var j = 0
        while j < 1000 do
          sum += j
          j += 1
        sum
      }
    }
    Await.result(Future.sequence(futures), 5.minutes)

  // 通訊測試 (使用 BlockingQueue 模擬 Channel)
  def channelCommunication(messages: Int): Unit =
    import java.util.concurrent.LinkedBlockingQueue

    val queue = new LinkedBlockingQueue[Int](100)
    val latch = new CountDownLatch(1)

    // 生產者
    Future {
      var i = 0
      while i < messages do
        queue.put(i)
        i += 1
      queue.put(-1) // 結束信號
    }

    // 消費者
    Future {
      var sum = 0L
      var continue = true
      while continue do
        val v = queue.take()
        if v == -1 then continue = false
        else sum += v
      latch.countDown()
    }

    latch.await()

  // Worker Pool
  def workerPool(workers: Int, jobs: Int): Unit =
    val executor = Executors.newFixedThreadPool(workers)
    implicit val ec: ExecutionContext = ExecutionContext.fromExecutor(executor)

    val futures = (0 until jobs).map { j =>
      Future {
        var result = 0
        var i = 0
        while i < 1000 do
          result += i * j
          i += 1
        result
      }
    }

    Await.result(Future.sequence(futures), 5.minutes)
    executor.shutdown()

  // 並行求和
  def parallelSum(arr: Array[Int], parallelism: Int): Long =
    val chunkSize = arr.length / parallelism

    val futures = (0 until parallelism).map { i =>
      val start = i * chunkSize
      val end = if i == parallelism - 1 then arr.length else start + chunkSize

      Future {
        var sum = 0L
        var j = start
        while j < end do
          sum += arr(j)
          j += 1
        sum
      }
    }

    Await.result(Future.sequence(futures), 5.minutes).sum
