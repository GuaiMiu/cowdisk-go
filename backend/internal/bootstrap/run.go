package bootstrap

import (
	_ "backend/docs"
	"log/slog"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"backend/internal/cache"
	"backend/internal/database"
	"backend/internal/middleware"
	"backend/internal/pkg/dbname"
	"backend/internal/pkg/xlog"
	"backend/internal/router"
)

func Run() error {
	cfg := LoadConfig()
	if err := xlog.Init(cfg.LogDir, cfg.LogFileName); err != nil {
		return err
	}
	// 启动时先设置统一表名前缀，保证迁移和运行期查询表名一致。
	dbname.SetPrefix(cfg.DBTablePrefix)

	dbClient, err := database.Open(cfg.DBDriver, cfg.DBDSN)
	if err != nil {
		return err
	}
	sqlDB, err := dbClient.DB()
	if err != nil {
		return err
	}
	defer func() {
		if err := sqlDB.Close(); err != nil {
			slog.Warn("close database failed", "error", err)
		}
	}()
	if err := database.ConfigurePool(dbClient, cfg.DBDriver); err != nil {
		return err
	}
	if err := database.AutoMigrate(dbClient); err != nil {
		return err
	}
	if err := database.Seed(dbClient); err != nil {
		return err
	}
	redisClient, err := cache.OpenOptional(cfg.RedisEnabled, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		return err
	}
	if redisClient != nil {
		defer func() {
			if err := redisClient.Close(); err != nil {
				slog.Warn("close redis failed", "error", err)
			}
		}()
	}

	gin.SetMode(cfg.GinMode)
	//gin.DefaultWriter = io.Discard
	//gin.DefaultErrorWriter = io.Discard
	engine := gin.New()
	if err := engine.SetTrustedProxies(nil); err != nil {
		return err
	}
	engine.Use(gin.Recovery())
	engine.Use(middleware.RequestID())
	engine.Use(middleware.AccessLogger())
	// 挂载 Swagger 文档路由，便于本地调试接口。
	engine.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.Register(engine, dbClient, cfg.AppName, cfg.GinMode, cfg.DBDriver, cfg.AuthConfig(), redisClient)
	registerFrontendRoutes(engine, cfg)

	addr := cfg.AppBind + ":" + cfg.AppPort
	slog.Info("CowDisk Server Start", "kind", "System", "event", "Server Start", "addr", addr, "mode", cfg.GinMode, "db_driver", cfg.DBDriver, "redis_enabled", redisClient != nil)
	return engine.Run(addr)
}

