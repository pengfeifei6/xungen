package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/middleware"
	"github.com/local/pdd-detection-backend/internal/response"
	"github.com/local/pdd-detection-backend/internal/service"
)

type AuthController struct {
	auth  *service.AuthService
	audit *service.AuditService
}

func NewAuthController(authService *service.AuthService, audit *service.AuditService) *AuthController {
	return &AuthController{auth: authService, audit: audit}
}

func (ctl *AuthController) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.auth.Login(c.Request.Context(), req.Code)
	if err != nil {
		writeError(c, err)
		return
	}
	if ctl.audit != nil {
		ctl.audit.Record(service.AuditEvent{
			UserID:     middleware.UserID(c),
			Action:     "user.profile.update",
			EntityType: "user",
			RequestID:  middleware.GetRequestID(c),
			IP:         c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
		})
	}
	response.Success(c, result)
}

func (ctl *AuthController) PasswordLogin(c *gin.Context) {
	var req dto.PasswordLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.auth.LoginWithPassword(req.Username, req.Password)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func (ctl *AuthController) UpdateProfile(c *gin.Context) {
	var req dto.UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.auth.UpdateProfile(middleware.UserID(c), req.Nickname, req.Avatar)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}
