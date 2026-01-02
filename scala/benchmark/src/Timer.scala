package benchmark

case class BenchmarkResult(name: String, durationNanos: Long):
  def milliseconds: Double = durationNanos / 1_000_000.0

object Timer:
  def measure(name: String)(fn: => Unit): BenchmarkResult =
    val start = System.nanoTime()
    fn
    val end = System.nanoTime()
    BenchmarkResult(name, end - start)
