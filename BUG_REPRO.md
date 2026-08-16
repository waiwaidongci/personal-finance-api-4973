# Bug Reproduce

## Bug 是什么

并发请求月度汇总时，缓存共享状态没有同步保护，多个 goroutine 会同时写同一个 map。

## 如何触发

```bash
go test -race ./internal/service -run TestMonthlySummaryConcurrentAccess
```

也可以直接跑：

```bash
go test -race ./...
```

## 错误信息

```text
WARNING: DATA RACE
Write at 0x... by goroutine ...:
  personal-finance-api/internal/service.(*monthlyCache).set()
      .../internal/service/monthly_cache.go:19
```
