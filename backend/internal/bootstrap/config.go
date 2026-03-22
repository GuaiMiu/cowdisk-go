package bootstrap

import (
	"fmt"
	"os"
	"strings"
	"time"

	authservice "backend/internal/domains/identity/service"

	"github.com/go-sql-driver/mysql"
)

type Config struct {
	AppName                  string
	AppBind                  string
	GinMode                  string
	LogDir                   string
	LogFileName              string
	ServeFrontend            bool
	FrontendDistDir          string
	DBDriver                 string
	DBDSN                    string
	DBTablePrefix            string
	TokenExpireHour          int64
	LoginMaxFailures         int32
	LoginFailureWindowMinute int64
	LoginLockHour            int64
	RedisEnabled             bool
	RedisAddr                string
	RedisPassword            string
	RedisDB                  int
	AppPort                  string
	EmailCodeExpireMinute    int64
	EmailCodeCooldownSecond  int64
	LoginChallengeMinute     int64
	SMTPHost                 string
	SMTPPort                 int
	SMTPUsername             string
	SMTPPassword             string
	SMTPFromAddress          string
}

func LoadConfig() Config {
	driver := strings.ToLower(strings.TrimSpace(getenv("DB_DRIVER", "sqlite")))
	dsn := getenv("DB_DSN", "")
	if dsn == "" && driver == "sqlite" {
		dsn = "./data/cowdisk.db"
	}
	if dsn == "" && driver == "mysql" {
		dsn = buildMySQLDSN()
	}

	return Config{
		AppName:                  getenv("APP_NAME", "cowdisk-go"),
		AppBind:                  getenv("APP_BIND", "0.0.0.0"),
		AppPort:                  getenv("APP_PORT", "8080"),
		GinMode:                  getenv("APP_ENV", "release"),
		LogDir:                   getenv("LOG_DIR", "./logs"),
		LogFileName:              getenv("LOG_FILE_NAME", "app.log"),
		ServeFrontend:            getenvBool("SERVE_FRONTEND", true),
		FrontendDistDir:          getenv("FRONTEND_DIST_DIR", "../fronted/dist"),
		DBDriver:                 driver,
		DBDSN:                    dsn,
		DBTablePrefix:            getenv("DB_TABLE_PREFIX", ""),
		TokenExpireHour:          getenvInt64("TOKEN_EXPIRE_HOUR", 2),
		LoginMaxFailures:         int32(getenvInt64("LOGIN_MAX_FAILURES", 5)),
		LoginFailureWindowMinute: getenvInt64("LOGIN_FAILURE_WINDOW_MINUTE", 10),
		LoginLockHour:            getenvInt64("LOGIN_LOCK_HOUR", 1),
		RedisEnabled:             getenvBool("REDIS_ENABLED", true),
		RedisAddr:                getenv("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:            os.Getenv("REDIS_PASSWORD"),
		RedisDB:                  getenvInt("REDIS_DB", 0),
		EmailCodeExpireMinute:    getenvInt64("EMAIL_CODE_EXPIRE_MINUTE", 5),
		EmailCodeCooldownSecond:  getenvInt64("EMAIL_CODE_COOLDOWN_SECOND", 60),
		LoginChallengeMinute:     getenvInt64("LOGIN_CHALLENGE_MINUTE", 10),
		SMTPHost:                 getenv("SMTP_HOST", ""),
		SMTPPort:                 getenvInt("SMTP_PORT", 25),
		SMTPUsername:             getenv("SMTP_USERNAME", ""),
		SMTPPassword:             os.Getenv("SMTP_PASSWORD"),
		SMTPFromAddress:          getenv("SMTP_FROM_ADDRESS", ""),
	}
}

func (c Config) AuthConfig() authservice.Config {
	return authservice.Config{
		AppName:            c.AppName,
		TokenExpireHour:    c.TokenExpireHour,
		LoginMaxFailures:   c.LoginMaxFailures,
		LoginFailureWindow: time.Duration(c.LoginFailureWindowMinute) * time.Minute,
		LoginLockDuration:  time.Duration(c.LoginLockHour) * time.Hour,
		EmailCodeTTL:       time.Duration(c.EmailCodeExpireMinute) * time.Minute,
		EmailCodeCooldown:  time.Duration(c.EmailCodeCooldownSecond) * time.Second,
		LoginChallengeTTL:  time.Duration(c.LoginChallengeMinute) * time.Minute,
		Email: authservice.EmailConfig{
			SMTPHost:     c.SMTPHost,
			SMTPPort:     c.SMTPPort,
			SMTPUsername: c.SMTPUsername,
			SMTPPassword: c.SMTPPassword,
			FromAddress:  c.SMTPFromAddress,
		},
	}
}

func getenv(key string, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getenvInt64(key string, fallback int64) int64 {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var out int64
	_, err := fmt.Sscanf(v, "%d", &out)
	if err != nil || out <= 0 {
		return fallback
	}
	return out
}

func getenvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var out int
	_, err := fmt.Sscanf(v, "%d", &out)
	if err != nil || out < 0 {
		return fallback
	}
	return out
}

func getenvBool(key string, fallback bool) bool {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	switch strings.ToLower(v) {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

func buildMySQLDSN() string {
	cfg := mysql.Config{
		User:                 getenv("DB_USER", "root"),
		Passwd:               os.Getenv("DB_PASSWORD"),
		Net:                  "tcp",
		Addr:                 fmt.Sprintf("%s:%s", getenv("DB_HOST", "127.0.0.1"), getenv("DB_PORT", "3306")),
		DBName:               getenv("DB_NAME", "cowdisk"),
		ParseTime:            true,
		Loc:                  time.Local,
		AllowNativePasswords: true,
	}
	return cfg.FormatDSN()
}

