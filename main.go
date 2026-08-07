package main

import (
	"encoding/csv"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// 读 CSV，返回表头和行。第一行当表头。
func readCSV(path string) (header []string, rows [][]string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	defer f.Close()
	r := csv.NewReader(f)
	r.FieldsPerRecord = -1 // 容忍列数不齐
	records, err := r.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(records) == 0 {
		return nil, nil, fmt.Errorf("文件是空的")
	}
	return records[0], records[1:], nil
}

// 按列名取值，找不到返回空串
func colIndex(header []string, name string) int {
	for i, h := range header {
		if strings.EqualFold(strings.TrimSpace(h), name) {
			return i
		}
	}
	return -1
}

func main() {
	args := os.Args[1:]
	if len(args) < 2 {
		usage()
		return
	}
	cmd := args[0]
	file := args[1]
	header, rows, err := readCSV(file)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	switch cmd {
	case "headers":
		for i, h := range header {
			fmt.Printf("%d: %s\n", i, h)
		}
	case "rows":
		fmt.Println(len(rows))
	case "select":
		// go-csvq select 文件 列名 [过滤列=值]
		if len(args) < 3 {
			fmt.Println("select 要给列名")
			return
		}
		col := colIndex(header, args[2])
		if col < 0 {
			fmt.Fprintln(os.Stderr, "找不到列:", args[2])
			os.Exit(1)
		}
		filterCol, filterVal := -1, ""
		if len(args) >= 4 {
			parts := strings.SplitN(args[3], "=", 2)
			if len(parts) == 2 {
				filterCol = colIndex(header, parts[0])
				filterVal = parts[1]
			}
		}
		for _, row := range rows {
			if filterCol >= 0 && (filterCol >= len(row) || row[filterCol] != filterVal) {
				continue
			}
			if col < len(row) {
				fmt.Println(row[col])
			}
		}
	case "count":
		// go-csvq count 文件 列名 值  —— 统计某列等于某值的行数
		if len(args) < 4 {
			fmt.Println("count 要给 列名 值")
			return
		}
		col := colIndex(header, args[2])
		if col < 0 {
			fmt.Fprintln(os.Stderr, "找不到列:", args[2])
			os.Exit(1)
		}
		n := 0
		for _, row := range rows {
			if col < len(row) && row[col] == args[3] {
				n++
			}
		}
		fmt.Println(n)
	case "sum":
		// go-csvq sum 文件 列名 —— 把某列当数字加总
		if len(args) < 3 {
			fmt.Println("sum 要给列名")
			return
		}
		col := colIndex(header, args[2])
		if col < 0 {
			fmt.Fprintln(os.Stderr, "找不到列:", args[2])
			os.Exit(1)
		}
		var total float64
		for _, row := range rows {
			if col < len(row) {
				if v, err := strconv.ParseFloat(strings.TrimSpace(row[col]), 64); err == nil {
					total += v
				}
			}
		}
		fmt.Printf("%.2f\n", total)
	default:
		fmt.Println("不认识子命令:", cmd)
		usage()
	}
}

func usage() {
	fmt.Println("go-csvq 简单 CSV 查询，零依赖")
	fmt.Println("  go-csvq headers <文件>          列出列名和索引")
	fmt.Println("  go-csvq rows <文件>             行数")
	fmt.Println("  go-csvq select <文件> <列> [列=值]   取某列，可加过滤")
	fmt.Println("  go-csvq count <文件> <列> <值>  统计某列等于某值的行数")
	fmt.Println("  go-csvq sum <文件> <列>         某列求和")
}
