package controller

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/config"
	"github.com/local/pdd-detection-backend/internal/response"
	"gorm.io/gorm"
)

type SystemController struct {
	cfg *config.Config
	db  *gorm.DB
}

func NewSystemController(cfg *config.Config, db *gorm.DB) *SystemController {
	return &SystemController{cfg: cfg, db: db}
}

func (ctl *SystemController) Ready(c *gin.Context) {
	checks := map[string]string{}
	ready := true

	if err := ctl.pingDB(c.Request.Context()); err != nil {
		ready = false
		checks["database"] = err.Error()
	} else {
		checks["database"] = "ok"
	}

	if err := ctl.checkStorage(); err != nil {
		ready = false
		checks["storage"] = err.Error()
	} else {
		checks["storage"] = "ok"
	}

	data := gin.H{
		"status":                 "ok",
		"env":                    ctl.cfg.App.Env,
		"dbDriver":               ctl.cfg.Database.Driver,
		"storageDriver":          ctl.cfg.Storage.Driver,
		"adminPasswordLoginOpen": ctl.cfg.Admin.Enabled,
		"wxLoginMock":            ctl.cfg.WX.Mock,
		"checks":                 checks,
	}
	if !ready {
		data["status"] = "not_ready"
		c.JSON(http.StatusServiceUnavailable, response.Body{
			Code: http.StatusServiceUnavailable,
			Msg:  "service not ready",
			Data: data,
		})
		return
	}

	response.Success(c, data)
}

func (ctl *SystemController) pingDB(ctx context.Context) error {
	sqlDB, err := ctl.db.DB()
	if err != nil {
		return err
	}
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return sqlDB.PingContext(pingCtx)
}

func (ctl *SystemController) checkStorage() error {
	if err := os.MkdirAll(ctl.cfg.Storage.LocalDir, 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(ctl.cfg.Storage.LocalDir, ".ready-*")
	if err != nil {
		return err
	}
	name := file.Name()
	if err := file.Close(); err != nil {
		return err
	}
	return os.Remove(filepath.Clean(name))
}
