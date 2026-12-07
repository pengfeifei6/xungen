package main

import (
	"fmt"
	"log"
	"os"

	"github.com/local/pdd-detection-backend/internal/auth"
	"github.com/local/pdd-detection-backend/internal/config"
	"github.com/local/pdd-detection-backend/internal/controller"
	"github.com/local/pdd-detection-backend/internal/repository"
	"github.com/local/pdd-detection-backend/internal/router"
	"github.com/local/pdd-detection-backend/internal/service"
	"github.com/local/pdd-detection-backend/internal/wx"
	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	logger, err := zap.NewProduction()
	if cfg.App.Env != "prod" {
		logger, err = zap.NewDevelopment()
	}
	if err != nil {
		log.Fatal(err)
	}
	defer logger.Sync()

	if err := os.MkdirAll(cfg.Storage.LocalDir, 0755); err != nil {
		logger.Fatal("create storage directory failed", zap.Error(err))
	}

	db, err := repository.OpenDB(cfg.Database)
	if err != nil {
		logger.Fatal("open database failed", zap.Error(err))
	}
	if cfg.App.AutoMigrate {
		if err := repository.AutoMigrate(db); err != nil {
			logger.Fatal("auto migrate failed", zap.Error(err))
		}
	}

	repo := repository.New(db)
	tokenManager := auth.NewTokenManager(cfg.JWT.Secret, cfg.JWT.Expire)
	wxClient := wx.NewClient(cfg.WX)

	authService := service.NewAuthService(repo, wxClient, tokenManager, cfg.Admin)
	if err := authService.EnsureAdmin(); err != nil {
		logger.Fatal("ensure admin user failed", zap.Error(err))
	}
	familyService := service.NewFamilyService(repo)
	graveService := service.NewGraveService(repo, familyService)
	offlineService := service.NewOfflineService(repo, familyService, graveService)
	auditService := service.NewAuditService(repo, familyService)
	storageService := service.NewStorageService(cfg)

	app := router.New(cfg, logger, tokenManager, router.Controllers{
		Auth:    controller.NewAuthController(authService, auditService),
		Family:  controller.NewFamilyController(familyService, graveService, offlineService, auditService),
		Grave:   controller.NewGraveController(graveService, auditService),
		Storage: controller.NewStorageController(storageService, cfg),
		System:  controller.NewSystemController(cfg, db),
	})

	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	logger.Info("api server listening",
		zap.String("addr", addr),
		zap.String("public_base_url", cfg.Server.PublicBaseURL),
		zap.String("db_driver", cfg.Database.Driver),
	)
	if err := app.Run(addr); err != nil {
		logger.Fatal("server stopped", zap.Error(err))
	}
}
