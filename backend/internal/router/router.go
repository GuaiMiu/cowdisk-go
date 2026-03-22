package router

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"

	iam "backend/internal/domains/iam"
	adminhandler "backend/internal/domains/iam/handler"
	adminrepo "backend/internal/domains/iam/repository"
	adminservice "backend/internal/domains/iam/service"
	identity "backend/internal/domains/identity"
	authhandler "backend/internal/domains/identity/handler"
	authrepo "backend/internal/domains/identity/repository"
	authservice "backend/internal/domains/identity/service"
	"backend/internal/domains/system"
	systemhandler "backend/internal/domains/system/handler"
	systemrepo "backend/internal/domains/system/repository"
	systemservice "backend/internal/domains/system/service"
	"backend/internal/middleware"
)

func Register(engine *gin.Engine, dbClient *gorm.DB, appName string, ginMode string, dbDriver string, authCfg authservice.Config, redisClient *redis.Client) {
	userRepo := authrepo.NewUserRepository(dbClient)
	authFactorRepo := authrepo.NewUserAuthFactorRepository(dbClient)
	preferencesRepo := authrepo.NewUserPreferencesRepository(dbClient)
	totpFactorRepo := authrepo.NewUserTotpFactorRepository(dbClient)
	recoveryCodeRepo := authrepo.NewUserRecoveryCodeRepository(dbClient)
	verificationRepo := authrepo.NewAuthVerificationRepository(dbClient, redisClient)
	challengeRepo := authrepo.NewAuthChallengeRepository(dbClient, redisClient)
	sessionRepo := authrepo.NewSessionRepository(dbClient, redisClient)
	permissionRepo := adminrepo.NewRepository(dbClient)
	userManageRepo := adminrepo.NewUserManageRepository(dbClient)
	roleManageRepo := adminrepo.NewRoleManageRepository(dbClient)
	menuManageRepo := adminrepo.NewMenuManageRepository(dbClient)
	lockManager := authservice.NewRedisLoginLockManager(userRepo, redisClient, authCfg)
	authSvc := authservice.NewAuthService(userRepo, authFactorRepo, preferencesRepo, totpFactorRepo, recoveryCodeRepo, verificationRepo, challengeRepo, sessionRepo, permissionRepo, lockManager, authCfg)
	authHandler := authhandler.NewHandler(authSvc, authSvc, authSvc, authSvc)

	manageSvc := adminservice.NewAdminService(userManageRepo, roleManageRepo, menuManageRepo)
	adminHandler := adminhandler.NewHandler(manageSvc, manageSvc, manageSvc)

	systemInfoRepo := systemrepo.NewInfoRepository(dbClient, redisClient)
	systemConfigRepo := systemrepo.NewConfigRepository(dbClient)
	systemInfoSvc := systemservice.NewInfoService(systemInfoRepo, systemservice.InfoServiceConfig{
		AppName:   appName,
		GinMode:   ginMode,
		DBDriver:  dbDriver,
		StartedAt: time.Now(),
	})
	systemConfigSvc := systemservice.NewConfigService(systemConfigRepo)
	systemHandler := systemhandler.NewHandler(systemInfoSvc, systemConfigSvc)

	authn := middleware.Authenticate(userRepo, sessionRepo)
	authorize := func(permission string) gin.HandlerFunc {
		// 闭包复用授权中间件，避免每条路由重复拼装依赖。
		return middleware.Authorize(userRepo, permissionRepo, permission)
	}

	v1 := engine.Group("/api/v1")
	{
		identity.RegisterRoutes(v1, authHandler, authn)
		iam.RegisterRoutes(v1, adminHandler, authn, authorize)
		system.RegisterRoutes(v1, systemHandler, authn, authorize)
	}
}
