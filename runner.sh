#!/bin/bash

# Golang vs Scala 效能比較執行腳本
# 使用方式: ./runner.sh

set -e

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
GO_DIR="$SCRIPT_DIR/golang"
SCALA_DIR="$SCRIPT_DIR/scala"
REPORT_FILE="$SCRIPT_DIR/BENCHMARK_REPORT.md"

# 顏色定義
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}╔════════════════════════════════════════════════════════════════╗${NC}"
echo -e "${BLUE}║        Golang vs Scala 效能比較 Benchmark Suite               ║${NC}"
echo -e "${BLUE}╚════════════════════════════════════════════════════════════════╝${NC}"
echo ""

# 檢查工具
check_requirements() {
    echo -e "${YELLOW}[檢查環境]${NC}"

    if ! command -v go &> /dev/null; then
        echo -e "${RED}錯誤: 找不到 Go，請先安裝 Go${NC}"
        exit 1
    fi
    echo -e "  ✓ Go: $(go version | cut -d' ' -f3)"

    if ! command -v mill &> /dev/null; then
        echo -e "${RED}錯誤: 找不到 Mill，請先安裝 Mill${NC}"
        echo "  安裝指令: curl -L https://github.com/com-lihaoyi/mill/releases/download/0.11.6/0.11.6 > mill && chmod +x mill"
        exit 1
    fi
    echo -e "  ✓ Mill: $(mill --version 2>/dev/null | grep 'Mill Build Tool' | head -1 || echo 'installed')"

    if ! command -v java &> /dev/null; then
        echo -e "${RED}錯誤: 找不到 Java，請先安裝 JDK${NC}"
        exit 1
    fi
    echo -e "  ✓ Java: $(java -version 2>&1 | head -1)"
    echo ""
}

# 編譯 Go
build_go() {
    echo -e "${YELLOW}[編譯 Go 專案]${NC}"
    cd "$GO_DIR"
    go build -o benchmark_go .
    echo -e "  ${GREEN}✓ Go 編譯完成${NC}"
    echo ""
}

# 編譯 Scala
build_scala() {
    echo -e "${YELLOW}[編譯 Scala 專案]${NC}"
    cd "$SCALA_DIR"
    mill benchmark.compile 2>&1 | grep -v "^====\|^\[" || true
    echo -e "  ${GREEN}✓ Scala 編譯完成${NC}"
    echo ""
}

# 執行 Go Benchmark
run_go() {
    echo -e "${YELLOW}[執行 Go Benchmark]${NC}"
    cd "$GO_DIR"
    GO_OUTPUT=$(./benchmark_go)
    echo "$GO_OUTPUT" | grep -v "__JSON_RESULTS__"
    GO_JSON=$(echo "$GO_OUTPUT" | grep -A1 "__JSON_RESULTS__" | tail -1)
    echo ""
}

# 執行 Scala Benchmark
run_scala() {
    echo -e "${YELLOW}[執行 Scala Benchmark]${NC}"
    cd "$SCALA_DIR"

    # 先暖機 JVM
    echo -e "  ${BLUE}JVM 暖機中...${NC}"
    mill benchmark.run 2>&1 | head -5 > /dev/null || true

    SCALA_OUTPUT=$(mill benchmark.run 2>&1 | grep -v "^====\|^\[")
    echo "$SCALA_OUTPUT" | grep -v "__JSON_RESULTS__"
    SCALA_JSON=$(echo "$SCALA_OUTPUT" | grep -A1 "__JSON_RESULTS__" | tail -1)
    echo ""
}

# 產生報告
generate_report() {
    echo -e "${YELLOW}[產生比較報告]${NC}"

    # 解析 JSON 並產生報告
    cd "$SCRIPT_DIR"

    cat > "$REPORT_FILE" << 'HEADER'
# Golang vs Scala 效能比較報告

HEADER

    echo "## 測試環境" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"
    echo "| 項目 | 值 |" >> "$REPORT_FILE"
    echo "|------|-----|" >> "$REPORT_FILE"
    echo "| 作業系統 | $(uname -s) $(uname -r) |" >> "$REPORT_FILE"
    echo "| CPU | $(grep 'model name' /proc/cpuinfo 2>/dev/null | head -1 | cut -d: -f2 | xargs || echo 'N/A') |" >> "$REPORT_FILE"
    echo "| 記憶體 | $(free -h 2>/dev/null | grep Mem | awk '{print $2}' || echo 'N/A') |" >> "$REPORT_FILE"
    echo "| Go 版本 | $(go version | cut -d' ' -f3) |" >> "$REPORT_FILE"
    echo "| Scala 版本 | 3.3.1 |" >> "$REPORT_FILE"
    echo "| Java 版本 | $(java -version 2>&1 | head -1 | cut -d'"' -f2) |" >> "$REPORT_FILE"
    echo "| 測試時間 | $(date '+%Y-%m-%d %H:%M:%S') |" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    echo "## 測試結果" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"

    # 使用簡單的方式解析 JSON 並產生表格
    python3 << PYTHON_SCRIPT
import json

go_json = '''$GO_JSON'''
scala_json = '''$SCALA_JSON'''

try:
    go_results = {r['name']: r['ms'] for r in json.loads(go_json)}
    scala_results = {r['name']: r['ms'] for r in json.loads(scala_json)}
except:
    print("JSON 解析錯誤")
    exit(1)

test_names = {
    'fibonacci_recursive': 'Fibonacci 遞迴 (n=40)',
    'fibonacci_iterative': 'Fibonacci 迭代 (1000次)',
    'quicksort': '快速排序 (1M 元素)',
    'prime_sieve': '質數篩選 (n=1M)',
    'matrix_multiply': '矩陣乘法 (300x300)',
    'file_write': '檔案寫入 (10萬行)',
    'file_read': '檔案讀取',
    'json_serialize': 'JSON 序列化 (10萬筆)',
    'json_deserialize': 'JSON 反序列化',
    'goroutine_spawn': '並行任務產生 (10萬)',
    'channel_comm': 'Channel 通訊 (100萬)',
    'worker_pool': 'Worker Pool (10w/1萬j)',
    'parallel_sum': '並行求和 (10M/8核)'
}

print("| 測試項目 | Golang (ms) | Scala (ms) | 差異 | 勝者 |")
print("|----------|-------------|------------|------|------|")

for key, name in test_names.items():
    go_ms = go_results.get(key, 0)
    scala_ms = scala_results.get(key, 0)

    if go_ms > 0 and scala_ms > 0:
        diff = ((scala_ms - go_ms) / go_ms) * 100
        if diff > 0:
            winner = "🏆 Go"
            diff_str = f"+{diff:.1f}%"
        elif diff < 0:
            winner = "🏆 Scala"
            diff_str = f"{diff:.1f}%"
        else:
            winner = "平手"
            diff_str = "0%"
    else:
        diff_str = "N/A"
        winner = "N/A"

    print(f"| {name} | {go_ms:.2f} | {scala_ms:.2f} | {diff_str} | {winner} |")
PYTHON_SCRIPT >> "$REPORT_FILE"

    echo "" >> "$REPORT_FILE"
    echo "## 分析說明" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"
    echo "### 計算密集型" >> "$REPORT_FILE"
    echo "- Fibonacci 遞迴：測試函數呼叫開銷" >> "$REPORT_FILE"
    echo "- Fibonacci 迭代：測試基本算術運算" >> "$REPORT_FILE"
    echo "- 快速排序：測試陣列操作與記憶體分配" >> "$REPORT_FILE"
    echo "- 質數篩選：測試迴圈與陣列存取" >> "$REPORT_FILE"
    echo "- 矩陣乘法：測試巢狀迴圈效能" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"
    echo "### I/O 密集型" >> "$REPORT_FILE"
    echo "- 檔案讀寫：測試緩衝 I/O 效能" >> "$REPORT_FILE"
    echo "- JSON 處理：測試序列化/反序列化效能" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"
    echo "### 並行處理" >> "$REPORT_FILE"
    echo "- Goroutine vs Future：輕量級並行單元效能" >> "$REPORT_FILE"
    echo "- Channel 通訊：並行通訊機制效能" >> "$REPORT_FILE"
    echo "- Worker Pool：工作池模式效能" >> "$REPORT_FILE"
    echo "- 並行求和：實際並行計算效能" >> "$REPORT_FILE"
    echo "" >> "$REPORT_FILE"
    echo "---" >> "$REPORT_FILE"
    echo "*報告由 Golang vs Scala Benchmark Suite 自動產生*" >> "$REPORT_FILE"

    echo -e "  ${GREEN}✓ 報告已產生: $REPORT_FILE${NC}"
    echo ""
}

# 顯示結果摘要
show_summary() {
    echo -e "${BLUE}╔════════════════════════════════════════════════════════════════╗${NC}"
    echo -e "${BLUE}║                        測試完成                                ║${NC}"
    echo -e "${BLUE}╚════════════════════════════════════════════════════════════════╝${NC}"
    echo ""
    echo -e "報告檔案: ${GREEN}$REPORT_FILE${NC}"
    echo ""
    echo "使用以下指令查看報告:"
    echo "  cat $REPORT_FILE"
    echo ""
}

# 清理
cleanup() {
    rm -f "$GO_DIR/benchmark_go"
    rm -f /tmp/go_benchmark_test.txt
    rm -f /tmp/scala_benchmark_test.txt
}

# 主程式
main() {
    check_requirements
    build_go
    build_scala
    run_go
    run_scala
    generate_report
    show_summary
    cleanup
}

# 執行
main "$@"
