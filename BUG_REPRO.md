# Bug Reproduce

## Bug 是什么

交易列表分页错位，第一页拿不到正确的第一页数据，返回条目数量和页码都不符合分页参数。

## 如何触发

```bash
go test ./internal/handler -run TestHandlerListPagination -count=20
```

也可以直接跑：

```bash
go test ./... -count=20
```

## 错误信息

```text
--- FAIL: TestHandlerListPagination (0.00s)
    pagination_regression_test.go:39: page 1 expected total=5 len=2, got total=5 len=5
```
