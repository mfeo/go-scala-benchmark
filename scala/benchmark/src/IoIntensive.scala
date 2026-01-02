package benchmark

import java.io._
import upickle.default._

case class NestedData(field1: String, field2: Int) derives ReadWriter
case class TestData(id: Int, name: String, values: Array[Int], nested: NestedData) derives ReadWriter

object IoIntensive:

  // 寫入檔案
  def writeFile(filename: String, lines: Int): Unit =
    val writer = new BufferedWriter(new FileWriter(filename))
    val line = "Hello, this is a benchmark test line. " * 10 + "\n"
    var i = 0
    while i < lines do
      writer.write(line)
      i += 1
    writer.close()

  // 讀取檔案
  def readFile(filename: String): Int =
    val reader = new BufferedReader(new FileReader(filename))
    var lineCount = 0
    var line = reader.readLine()
    while line != null do
      lineCount += 1
      line = reader.readLine()
    reader.close()
    lineCount

  // 產生測試資料
  def generateTestData(count: Int): Array[TestData] =
    (0 until count).map { i =>
      TestData(
        id = i,
        name = s"Test Item ${('A' + i % 26).toChar}",
        values = Array(i, i * 2, i * 3, i * 4, i * 5),
        nested = NestedData("Nested value", i * 100)
      )
    }.toArray

  // JSON 序列化
  def jsonSerialize(data: Array[TestData]): String =
    write(data)

  // JSON 反序列化
  def jsonDeserialize(json: String): Array[TestData] =
    read[Array[TestData]](json)
