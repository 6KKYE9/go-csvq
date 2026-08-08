# go-csvq

复制粘贴改格式改到手酸？这玩意儿一行就搞定。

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
