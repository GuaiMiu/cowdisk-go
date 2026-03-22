package xlog

import (
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
)

// Init 初始化全局 slog，统一输出 JSON 日志到文件和标准输出。
func Init(logDir string, logFileName string) error {
	writer, err := buildWriter(logDir, logFileName)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))
	slog.SetDefault(logger)
	return nil
}

func buildWriter(logDir string, logFileName string) (io.Writer, error) {
	dir := strings.TrimSpace(logDir)
	if dir == "" {
		dir = "./logs"
	}
	filename := strings.TrimSpace(logFileName)
	if filename == "" {
		filename = "app.log"
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// 统一按追加模式写日志文件，避免服务重启覆盖历史排障记录。
	file, err := os.OpenFile(filepath.Join(dir, filename), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return nil, err
	}
	return io.MultiWriter(os.Stdout, file), nil
}
