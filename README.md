# Golang vs Scala 效能比較 Benchmark Suite

這個專案用於比較 Golang 和 Scala 3 在不同場景下的執行效能。

## 專案結構

```
go-scala/
├── golang/                    # Go 專案
│   ├── go.mod
│   ├── main.go               # 主程式
│   ├── benchmarks/           # 效能測試模組
│   │   ├── cpu_intensive.go  # 計算密集型
│   │   ├── io_intensive.go   # I/O 密集型
│   │   └── concurrent.go     # 並行處理
│   └── utils/
│       └── timer.go          # 計時工具
│
├── scala/                     # Scala 專案
│   ├── build.mill            # Mill 建置設定
│   └── benchmark/src/        # 原始碼
│       ├── Main.scala
│       ├── Timer.scala
│       ├── CpuIntensive.scala
│       ├── IoIntensive.scala
│       └── Concurrent.scala
│
├── runner.sh                  # 統一執行腳本
└── BENCHMARK_REPORT.md        # 測試報告 (執行後產生)
```

## 環境需求

- **Go**: 1.21 或更新版本
- **Mill**: 0.11.x 或更新版本
- **Java**: JDK 11 或更新版本 (Scala 需要)
- **Python3**: 用於報告產生

### 安裝 Mill

```bash
# macOS
brew install mill

# Linux
curl -L https://github.com/com-lihaoyi/mill/releases/download/0.11.6/0.11.6 > mill
chmod +x mill
sudo mv mill /usr/local/bin/
```

## 使用方式

### 執行完整測試

```bash
./runner.sh
```

這會：
1. 編譯 Go 和 Scala 專案
2. 執行所有效能測試
3. 產生比較報告 `BENCHMARK_REPORT.md`

### 單獨執行 Go 測試

```bash
cd golang
go run .
```

### 單獨執行 Scala 測試

```bash
cd scala
mill benchmark.run
```

## 測試項目

### 計算密集型 (CPU Intensive)

| 測試 | 說明 |
|------|------|
| Fibonacci 遞迴 | 測試函數呼叫效能 (n=40) |
| Fibonacci 迭代 | 測試基本運算效能 (1000次迭代) |
| 快速排序 | 排序 100 萬個整數 |
| 質數篩選 | Eratosthenes 篩法 (n=100萬) |
| 矩陣乘法 | 300x300 矩陣相乘 |

### I/O 密集型 (I/O Intensive)

| 測試 | 說明 |
|------|------|
| 檔案寫入 | 寫入 10 萬行資料 |
| 檔案讀取 | 讀取測試檔案 |
| JSON 序列化 | 序列化 10 萬筆資料 |
| JSON 反序列化 | 反序列化 JSON |

### 並行處理 (Concurrent)

| 測試 | 說明 |
|------|------|
| Goroutine/Future | 產生 10 萬個並行任務 |
| Channel 通訊 | 100 萬次訊息傳遞 |
| Worker Pool | 10 個 worker 處理 1 萬個任務 |
| 並行求和 | 1000 萬元素、8 核心並行 |

## 測試結果說明

執行測試後，`BENCHMARK_REPORT.md` 會包含：

- 測試環境資訊
- 各項測試的執行時間 (毫秒)
- 效能差異百分比
- 每項測試的勝者

## 注意事項

1. **JVM 暖機**: Scala 首次執行會較慢 (JIT 編譯)，腳本會先暖機
2. **記憶體**: 部分測試需要較大記憶體，建議至少 4GB
3. **公平性**: Go 編譯成原生碼，Scala 運行在 JVM 上，這是設計上的差異

## 自訂測試

### 修改測試參數

在各個 benchmark 檔案中可以調整：
- 陣列大小
- 迭代次數
- 並行數量

### 新增測試

1. 在 `golang/benchmarks/` 新增 Go 函數
2. 在 `scala/benchmark/src/` 新增 Scala 物件
3. 在主程式中呼叫並記錄結果
