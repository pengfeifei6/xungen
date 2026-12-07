package config

import (
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	App      AppConfig
	Server   ServerConfig
	Database DatabaseConfig
	JWT      JWTConfig
	WX       WXConfig
	Storage  StorageConfig
	Admin    AdminConfig
	Security SecurityConfig
}

type AppConfig struct {
	Env         string
	AutoMigrate bool
}

type ServerConfig struct {
	Host          string
	Port          int
	PublicBaseURL string
}

type DatabaseConfig struct {
	Driver string
	DSN    string
}

type JWTConfig struct {
	Secret string
	Expire time.Duration
}

type WXConfig struct {
	AppID       string
	Secret      string
	Mock        bool
	MockOpenID  string
	MockUnionID string
}

type AdminConfig struct {
	Enabled  bool
	Username string
	Password string
	Nickname string
}

type StorageConfig struct {
	Driver            string
	LocalDir          string
	URLPrefix         string
	TokenSecret       string
	PresignTTL        time.Duration
	MaxUploadSizeByte int64
}

type SecurityConfig struct {
	CORSAllowedOrigins []string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	viper.SetDefault("APP_ENV", "dev")
	viper.SetDefault("AUTO_MIGRATE", true)
	viper.SetDefault("SERVER_HOST", "0.0.0.0")
	viper.SetDefault("SERVER_PORT", 8000)
	viper.SetDefault("PUBLIC_BASE_URL", "http://127.0.0.1:8000")
	viper.SetDefault("DB_DRIVER", "sqlite")
	viper.SetDefault("DB_DSN", "data/app.db")
	viper.SetDefault("JWT_SECRET", "change-me-in-production")
	viper.SetDefault("JWT_EXPIRE_HOURS", 168)
	viper.SetDefault("WX_LOGIN_MOCK", true)
	viper.SetDefault("WX_MOCK_OPENID", "mock_local_wechat_user")
	viper.SetDefault("WX_MOCK_UNIONID", "mock_local_union")
	viper.SetDefault("ADMIN_PASSWORD_LOGIN_ENABLED", true)
	viper.SetDefault("ADMIN_USERNAME", "admin")
	viper.SetDefault("ADMIN_PASSWORD", "admin123456")
	viper.SetDefault("ADMIN_NICKNAME", "管理员")
	viper.SetDefault("STORAGE_DRIVER", "local")
	viper.SetDefault("STORAGE_LOCAL_DIR", "storage/uploads")
	viper.SetDefault("STORAGE_URL_PREFIX", "/uploads")
	viper.SetDefault("STORAGE_PRESIGN_TTL_MINUTES", 15)
	viper.SetDefault("STORAGE_MAX_UPLOAD_MB", 20)
	viper.SetDefault("CORS_ALLOWED_ORIGINS", "*")

	viper.AutomaticEnv()

	jwtSecret := viper.GetString("JWT_SECRET")
	storageSecret := viper.GetString("STORAGE_TOKEN_SECRET")
	if storageSecret == "" {
		storageSecret = jwtSecret
	}

	cfg := &Config{
		App: AppConfig{
			Env:         viper.GetString("APP_ENV"),
			AutoMigrate: viper.GetBool("AUTO_MIGRATE"),
		},
		Server: ServerConfig{
			Host:          viper.GetString("SERVER_HOST"),
			Port:          viper.GetInt("SERVER_PORT"),
			PublicBaseURL: strings.TrimRight(viper.GetString("PUBLIC_BASE_URL"), "/"),
		},
		Database: DatabaseConfig{
			Driver: strings.ToLower(viper.GetString("DB_DRIVER")),
			DSN:    viper.GetString("DB_DSN"),
		},
		JWT: JWTConfig{
			Secret: jwtSecret,
			Expire: time.Duration(viper.GetInt("JWT_EXPIRE_HOURS")) * time.Hour,
		},
		WX: WXConfig{
			AppID:       viper.GetString("WX_APPID"),
			Secret:      viper.GetString("WX_SECRET"),
			Mock:        viper.GetBool("WX_LOGIN_MOCK"),
			MockOpenID:  strings.TrimSpace(viper.GetString("WX_MOCK_OPENID")),
			MockUnionID: strings.TrimSpace(viper.GetString("WX_MOCK_UNIONID")),
		},
		Admin: AdminConfig{
			Enabled:  viper.GetBool("ADMIN_PASSWORD_LOGIN_ENABLED"),
			Username: strings.TrimSpace(viper.GetString("ADMIN_USERNAME")),
			Password: viper.GetString("ADMIN_PASSWORD"),
			Nickname: strings.TrimSpace(viper.GetString("ADMIN_NICKNAME")),
		},
		Storage: StorageConfig{
			Driver:            strings.ToLower(viper.GetString("STORAGE_DRIVER")),
			LocalDir:          viper.GetString("STORAGE_LOCAL_DIR"),
			URLPrefix:         "/" + strings.Trim(viper.GetString("STORAGE_URL_PREFIX"), "/"),
			TokenSecret:       storageSecret,
			PresignTTL:        time.Duration(viper.GetInt("STORAGE_PRESIGN_TTL_MINUTES")) * time.Minute,
			MaxUploadSizeByte: int64(viper.GetInt("STORAGE_MAX_UPLOAD_MB")) * 1024 * 1024,
		},
		Security: SecurityConfig{
			CORSAllowedOrigins: splitCSV(viper.GetString("CORS_ALLOWED_ORIGINS")),
		},
	}

	return cfg, nil
}

func splitCSV(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			items = append(items, part)
		}
	}
	return items
}
