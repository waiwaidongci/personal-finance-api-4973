# Bug Reproduce

## Bug 是什么

查询交易列表时，服务会对一个未初始化的分类索引 map 写入数据，触发 nil pointer dereference。

## 如何触发

```bash
go test ./internal/service -run TestListDoesNotPanicOnCategoryIndex
```

也可以直接跑：

```bash
go test ./...
```

## 错误信息

```text
panic: runtime error: invalid memory address or nil pointer dereference
personal-finance-api/internal/service.(*Service).indexTransactions(...)
    .../internal/service/category_index.go:15
```
