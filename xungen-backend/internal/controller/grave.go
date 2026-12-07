package controller

import (
	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/middleware"
	"github.com/local/pdd-detection-backend/internal/response"
	"github.com/local/pdd-detection-backend/internal/service"
)

type GraveController struct {
	graves *service.GraveService
	audit  *service.AuditService
}

func NewGraveController(graves *service.GraveService, audit *service.AuditService) *GraveController {
	return &GraveController{graves: graves, audit: audit}
}

func (ctl *GraveController) Create(c *gin.Context) {
	var req dto.CreateGraveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.graves.Create(middleware.UserID(c), req)
	if err != nil {
		writeError(c, err)
		return
	}
	if ctl.audit != nil {
		ctl.audit.Record(service.AuditEvent{
			UserID:     middleware.UserID(c),
			FamilyID:   result.FamilyID,
			Action:     "grave.create",
			EntityType: "ancestor",
			EntityID:   result.ID,
			RequestID:  middleware.GetRequestID(c),
			IP:         c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
		})
	}
	response.Success(c, result)
}
