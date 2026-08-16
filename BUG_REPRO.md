# Bug Reproduce

## Bug 是什么

请求上下文取消后，创建、列表、月度汇总、更新和删除路径仍会继续执行数据库操作，取消信号没有向下游传递。

## 如何触发

```bash
go test ./internal/service -run TestServicePropagatesCanceledContext -count=20
```

也可以直接跑：

```bash
go test ./... -count=20
```

## 错误信息

```text
--- FAIL: TestServicePropagatesCanceledContext (0.00s)
    context_regression_test.go:34: Create did not propagate cancellation, got <nil>
```
