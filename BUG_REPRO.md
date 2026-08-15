# Bug 复现说明

## Bug 是什么

`Wrap` 使用 `fmt.Errorf("%s: %v", ...)` 包装错误，丢失 error chain，导致 `errors.Is` / `IsNotFound` 无法识别底层 `ErrNotFound`。

## 如何触发

```bash
go test ./internal/status/ -run 'TestRegressionWrapKeepsIsNotFound|TestIsNotFoundThroughWrap' -count=1 -v
go test ./internal/service/ -run 'TestLoadMissing|TestRegressionLoadMissingStillNotFound' -count=1 -v
```

## 错误信息（修前）

测试失败形态：`IsNotFound=false after Wrap` / `errors.Is failed`（非 panic）。

修后上述测试应 PASS；`go test ./...` 全绿。
