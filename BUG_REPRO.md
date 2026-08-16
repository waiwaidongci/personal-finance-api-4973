# Bug Reproduce

## Bug 是什么

更新或删除不存在的记录时，本应返回 404 的错误在传递过程中被包成普通错误，最终变成 500。

## 如何触发

```bash
go test ./internal/handler -run TestHandlerPreservesNotFoundClassification -count=20
```

也可以直接跑：

```bash
go test ./... -count=20
```

## 错误信息

```text
--- FAIL: TestHandlerPreservesNotFoundClassification (0.00s)
    error_classification_regression_test.go:15: update missing transaction expected 404, got 500 body={"code":50000,"data":null,"message":"internal server error"}
```
