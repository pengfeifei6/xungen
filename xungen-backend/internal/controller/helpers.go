package controller

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/response"
	"github.com/local/pdd-detection-backend/internal/service"
)

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrBadRequest):
		response.Fail(c, 400, "参数错误")
	case errors.Is(err, service.ErrUnauthorized):
		response.Unauthorized(c)
	case errors.Is(err, service.ErrForbidden):
		response.Fail(c, 403, "无权访问该家族圈")
	case errors.Is(err, service.ErrNotFound):
		response.Fail(c, 404, "资源不存在")
	default:
		response.Fail(c, 500, err.Error())
	}
}
