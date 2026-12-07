package router

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/auth"
	"github.com/local/pdd-detection-backend/internal/config"
	"github.com/local/pdd-detection-backend/internal/controller"
	"github.com/local/pdd-detection-backend/internal/middleware"
	"github.com/local/pdd-detection-backend/internal/response"
	"go.uber.org/zap"
)

type Controllers struct {
	Auth    *controller.AuthController
	Family  *controller.FamilyController
	Grave   *controller.GraveController
	Storage *controller.StorageController
	System  *controller.SystemController
}

func New(cfg *config.Config, logger *zap.Logger, tokens *auth.TokenManager, controllers Controllers) *gin.Engine {
	if cfg.App.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(middleware.RequestID())
	r.Use(gin.Recovery())
	r.Use(middleware.ZapLogger(logger))
	corsConfig := cors.Config{
		AllowMethods:     []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodOptions},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization", middleware.RequestIDHeader},
		ExposeHeaders:    []string{middleware.RequestIDHeader},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}
	if len(cfg.Security.CORSAllowedOrigins) == 0 || cfg.Security.CORSAllowedOrigins[0] == "*" {
		corsConfig.AllowAllOrigins = true
	} else {
		corsConfig.AllowOrigins = cfg.Security.CORSAllowedOrigins
	}
	r.Use(cors.New(corsConfig))

	r.GET("/healthz", func(c *gin.Context) {
		response.Success(c, gin.H{"status": "ok"})
	})
	if controllers.System != nil {
		r.GET("/readyz", controllers.System.Ready)
	}
	r.Static(cfg.Storage.URLPrefix, filepath.Clean(cfg.Storage.LocalDir))

	for _, prefix := range []string{"/api/v1", "/api/api/v1"} {
		registerV1(r.Group(prefix), tokens, controllers)
	}

	return r
}

func registerV1(v1 *gin.RouterGroup, tokens *auth.TokenManager, controllers Controllers) {
	loginLimit := middleware.RateLimit(30, time.Minute)
	joinLimit := middleware.RateLimit(20, time.Minute)
	authRequired := middleware.Auth(tokens)

	v1.GET("/health", func(c *gin.Context) {
		response.Success(c, gin.H{"status": "ok"})
	})
	v1.POST("/auth/login", loginLimit, controllers.Auth.Login)
	v1.POST("/auth/password-login", loginLimit, controllers.Auth.PasswordLogin)
	v1.POST("/auth/login-password", loginLimit, controllers.Auth.PasswordLogin)
	v1.POST("/oss/local-upload", controllers.Storage.LocalUpload)

	protected := v1.Group("")
	protected.Use(authRequired)
	protected.GET("/family/list", controllers.Family.List)
	protected.POST("/family/create", controllers.Family.Create)
	protected.POST("/family/join", joinLimit, controllers.Family.Join)
	protected.GET("/family/ancestors", controllers.Family.Ancestors)
	protected.GET("/family/:family_id/ancestors", controllers.Family.Ancestors)
	protected.GET("/family/members", controllers.Family.Members)
	protected.POST("/family/member/remove", controllers.Family.RemoveMember)
	protected.GET("/family/audit-logs", controllers.Family.AuditLogs)
	protected.GET("/offline/family/:family_id", controllers.Family.OfflinePacket)
	protected.GET("/family/offline-packet", controllers.Family.OfflinePacket)
	protected.POST("/grave/create", controllers.Grave.Create)
	protected.POST("/grave", controllers.Grave.Create)
	protected.POST("/grave/update", controllers.Grave.Update)
	protected.POST("/grave/delete", controllers.Grave.Delete)
	protected.POST("/grave/checkin", controllers.Grave.Checkin)
	protected.POST("/oss/sign", controllers.Storage.Sign)
	protected.POST("/user/profile", controllers.Auth.UpdateProfile)
}
