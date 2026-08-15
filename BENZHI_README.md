# statuswrap

给错误加上操作名前缀，并用 errors.Is / IsNotFound 判断。

## 构建 / 测试

```bash
go build ./...
go test ./... -count=1
go run ./cmd/wrapdemo
```

## 复现（有 Bug 的 base）

见 `BUG_REPRO.md`。
