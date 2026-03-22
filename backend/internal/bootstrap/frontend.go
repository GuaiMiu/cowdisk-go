package bootstrap

import (
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
)

func registerFrontendRoutes(engine *gin.Engine, cfg Config) {
	if !cfg.ServeFrontend {
		return
	}

	distDir, err := filepath.Abs(cfg.FrontendDistDir)
	if err != nil {
		slog.Warn("resolve frontend dist dir failed", "path", cfg.FrontendDistDir, "error", err)
		return
	}

	indexPath := filepath.Join(distDir, "index.html")
	if _, err := os.Stat(indexPath); err != nil {
		// 前端产物不存在时只记录告警，避免本地只跑 API 时直接启动失败。
		slog.Warn("frontend dist not found, skip static hosting", "path", indexPath, "error", err)
		return
	}

	assetsDir := filepath.Join(distDir, "assets")
	if _, err := os.Stat(assetsDir); err == nil {
		engine.StaticFS("/assets", gin.Dir(assetsDir, false))
	}

	faviconPath := filepath.Join(distDir, "favicon.ico")
	if _, err := os.Stat(faviconPath); err == nil {
		engine.StaticFile("/favicon.ico", faviconPath)
	}

	engine.NoRoute(func(c *gin.Context) {
		path := c.Request.URL.Path
		if strings.HasPrefix(path, "/api/") || strings.HasPrefix(path, "/swagger/") {
			c.JSON(http.StatusNotFound, gin.H{"message": "not found"})
			return
		}

		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			c.Status(http.StatusNotFound)
			return
		}

		// SPA 路由统一回退到 index.html，刷新前端 history 路径时不会落到 404。
		c.File(indexPath)
	})

	slog.Info("frontend static hosting enabled", "dist_dir", distDir)
}

