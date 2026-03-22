# Git 提交说明

## 建议提交标题

`fix(backend): 恢复基础 pkg 并调整 JSON 文件日志输出`

## 提交内容摘要

- 恢复后端缺失的基础 `pkg` 目录与公共能力，补齐 `dbname`、`xlog`、`password`、`token`、`uid`、`recoverycode`、`totp` 等基础包，解决后端整体编译报错问题。
- 将后端日志初始化改为 `slog JSON` 输出，并追加写入日志文件，便于后续排障和日志采集。
- 新增日志配置项 `LOG_DIR`、`LOG_FILE_NAME`，默认输出到 `backend/logs/app.log`。
- 保留控制台日志输出，避免本地开发时只能依赖文件查看日志。

## 影响范围

- 后端基础公共包恢复
- 后端日志初始化与配置加载

## 验证结果

- 在 `backend` 目录执行 `go test ./...` 通过。

## 涉及文件

- `backend/internal/pkg/dbname/table.go`
- `backend/internal/pkg/xlog/logger.go`
- `backend/internal/pkg/password/password.go`
- `backend/internal/pkg/token/opaque.go`
- `backend/internal/pkg/uid/sortable_id.go`
- `backend/internal/pkg/recoverycode/recoverycode.go`
- `backend/internal/pkg/totp/totp.go`
- `backend/internal/bootstrap/config.go`
- `backend/internal/bootstrap/run.go`
