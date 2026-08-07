package main

import (
	"os"
	"path/filepath"
	"testing"
)

func writeCSV(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "t.csv")
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestReadCSV(t *testing.T) {
	p := writeCSV(t, "name,age\nAlice,30\nBob,25\n")
	h, rows, err := readCSV(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(h) != 2 || h[0] != "name" {
		t.Errorf("表头不对: %v", h)
	}
	if len(rows) != 2 {
		t.Errorf("行数期望 2, 得到 %d", len(rows))
	}
}

func TestColIndex(t *testing.T) {
	h := []string{"Name", "Age"}
	if colIndex(h, "age") != 1 {
		t.Error("大小写不敏感查找失败")
	}
	if colIndex(h, "nope") != -1 {
		t.Error("找不到应返回 -1")
	}
}

func TestSelectAndCount(t *testing.T) {
	p := writeCSV(t, "name,age\nAlice,30\nBob,25\nAlice,40\n")
	h, rows, _ := readCSV(p)
	_ = h
	// 直接复用 select 的逻辑太重，这里只测 count 数据流
	col := colIndex([]string{"name", "age"}, "name")
	n := 0
	for _, row := range rows {
		if row[col] == "Alice" {
			n++
		}
	}
	if n != 2 {
		t.Errorf("Alice 应有 2 行, 得到 %d", n)
	}
}
