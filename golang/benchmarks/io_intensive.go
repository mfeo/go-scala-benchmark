package benchmarks

import (
	"bufio"
	"encoding/json"
	"os"
	"strings"
)

type TestData struct {
	ID      int      `json:"id"`
	Name    string   `json:"name"`
	Values  []int    `json:"values"`
	Nested  NestedData `json:"nested"`
}

type NestedData struct {
	Field1 string `json:"field1"`
	Field2 int    `json:"field2"`
}

// WriteFile 寫入大量資料到檔案
func WriteFile(filename string, lines int) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	line := strings.Repeat("Hello, this is a benchmark test line. ", 10) + "\n"

	for i := 0; i < lines; i++ {
		_, err := writer.WriteString(line)
		if err != nil {
			return err
		}
	}
	return writer.Flush()
}

// ReadFile 讀取檔案
func ReadFile(filename string) (int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	lineCount := 0
	for scanner.Scan() {
		lineCount++
		_ = scanner.Text()
	}
	return lineCount, scanner.Err()
}

// GenerateTestData 產生測試資料
func GenerateTestData(count int) []TestData {
	data := make([]TestData, count)
	for i := 0; i < count; i++ {
		data[i] = TestData{
			ID:   i,
			Name: "Test Item " + string(rune('A'+i%26)),
			Values: []int{i, i * 2, i * 3, i * 4, i * 5},
			Nested: NestedData{
				Field1: "Nested value",
				Field2: i * 100,
			},
		}
	}
	return data
}

// JSONSerialize JSON 序列化
func JSONSerialize(data []TestData) ([]byte, error) {
	return json.Marshal(data)
}

// JSONDeserialize JSON 反序列化
func JSONDeserialize(jsonData []byte) ([]TestData, error) {
	var data []TestData
	err := json.Unmarshal(jsonData, &data)
	return data, err
}
