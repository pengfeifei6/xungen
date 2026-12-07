package controller

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/config"
	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/response"
	"github.com/local/pdd-detection-backend/internal/service"
	filevalidator "github.com/local/pdd-detection-backend/pkg/validator"
)

type StorageController struct {
	storage *service.StorageService
	cfg     *config.Config
}

func NewStorageController(storage *service.StorageService, cfg *config.Config) *StorageController {
	return &StorageController{storage: storage, cfg: cfg}
}

func (ctl *StorageController) Sign(c *gin.Context) {
	var req dto.OssSignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.storage.Sign(req, requestBaseURL(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func (ctl *StorageController) LocalUpload(c *gin.Context) {
	key := c.Query("key")
	expires, err := strconv.ParseInt(c.Query("expires"), 10, 64)
	if err != nil || !ctl.storage.VerifyLocalUpload(key, expires, c.Query("token")) {
		response.FailWithStatus(c, http.StatusForbidden, 403, "上传签名无效")
		return
	}

	file, err := c.FormFile("file")
	if err != nil {
		response.Fail(c, 400, "未找到上传文件")
		return
	}
	if file.Size > ctl.cfg.Storage.MaxUploadSizeByte {
		response.Fail(c, 400, "文件过大")
		return
	}

	scene := strings.Split(key, "/")[0]
	if _, ok := filevalidator.ValidateUpload(scene, key); !ok || !filevalidator.ValidateMime(scene, file.Header.Get("Content-Type")) {
		response.Fail(c, 400, "文件类型不允许")
		return
	}

	target, ok := ctl.storage.LocalPathForKey(key)
	if !ok {
		response.Fail(c, 400, "文件路径非法")
		return
	}
	if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
		writeError(c, err)
		return
	}
	if err := c.SaveUploadedFile(file, target); err != nil {
		writeError(c, err)
		return
	}

	fileURL := requestBaseURL(c) + ctl.cfg.Storage.URLPrefix + "/" + key
	response.Success(c, dto.OssSignResponse{
		FileURL:     fileURL,
		ResourceURL: fileURL,
		Headers:     map[string]string{},
		FormData:    map[string]string{},
	})
}

func requestBaseURL(c *gin.Context) string {
	proto := c.GetHeader("X-Forwarded-Proto")
	if proto == "" {
		proto = "http"
	}
	host := c.GetHeader("X-Forwarded-Host")
	if host == "" {
		host = c.Request.Host
	}
	if host == "" {
		return ""
	}
	return proto + "://" + host
}
