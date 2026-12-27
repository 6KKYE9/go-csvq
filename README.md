# go-csvq

一张 CSV 想按列挑几行、数个数、求个和，又不想为这点事开 Excel 等半天。

## 用法

```bash
go run . headers data.csv              # 列出列名和索引
go run . rows data.csv                 # 行数
go run . select data.csv name          # 取出 name 列
go run . select data.csv name age=30  # 取 name，但只保留 age=30 的行
go run . count data.csv city 北京      # 统计 city 列等于 北京 的行数
go run . sum data.csv amount           # amount 列求和
```

列名查找不区分大小写。大文件就别用了，它把整张表读进内存，纯图个轻巧方便。
