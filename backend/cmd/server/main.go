// @title CowDisk API
// @version 1.0
// @description CowDisk backend API
// @BasePath /api/v1
// @schemes http https
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description 使用 Bearer Token，例如：Bearer {token}
package main

import (
	"backend/internal/bootstrap"
	"log/slog"
	"os"
)

func main() {
	if err := bootstrap.Run(); err != nil {
		slog.Error("server exited", "error", err)
		os.Exit(1)
	}
}

