package controller

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/middleware"
	"github.com/local/pdd-detection-backend/internal/response"
	"github.com/local/pdd-detection-backend/internal/service"
)

type FamilyController struct {
	families *service.FamilyService
	graves   *service.GraveService
	offline  *service.OfflineService
	audit    *service.AuditService
}

func NewFamilyController(families *service.FamilyService, graves *service.GraveService, offline *service.OfflineService, audit *service.AuditService) *FamilyController {
	return &FamilyController{
		families: families,
		graves:   graves,
		offline:  offline,
		audit:    audit,
	}
}

func (ctl *FamilyController) List(c *gin.Context) {
	result, err := ctl.families.List(middleware.UserID(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func (ctl *FamilyController) Create(c *gin.Context) {
	var req dto.CreateFamilyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.families.Create(middleware.UserID(c), req.Name)
	if err != nil {
		writeError(c, err)
		return
	}
	ctl.recordAudit(c, result.ID, "family.create", "family", result.ID, "")
	response.Success(c, result)
}

func (ctl *FamilyController) Join(c *gin.Context) {
	var req dto.JoinFamilyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	result, err := ctl.families.Join(middleware.UserID(c), req.Code())
	if err != nil {
		writeError(c, err)
		return
	}
	ctl.recordAudit(c, result.ID, "family.join", "family", result.ID, "")
	response.Success(c, result)
}

func (ctl *FamilyController) Members(c *gin.Context) {
	familyID := familyIDFromRequest(c)
	result, err := ctl.families.ListMembers(middleware.UserID(c), familyID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func (ctl *FamilyController) RemoveMember(c *gin.Context) {
	var req dto.RemoveFamilyMemberRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Fail(c, 400, "参数错误")
		return
	}

	if err := ctl.families.RemoveMember(middleware.UserID(c), req.FamilyID, req.UserID); err != nil {
		writeError(c, err)
		return
	}
	ctl.recordAudit(c, req.FamilyID, "family.member.remove", "user", strconv.FormatUint(req.UserID, 10), "")
	response.Success(c, gin.H{"removed": true})
}

func (ctl *FamilyController) AuditLogs(c *gin.Context) {
	familyID := familyIDFromRequest(c)
	limit, _ := strconv.Atoi(c.Query("limit"))
	result, err := ctl.audit.ListFamilyLogs(middleware.UserID(c), familyID, limit)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func (ctl *FamilyController) Ancestors(c *gin.Context) {
	familyID := familyIDFromRequest(c)
	result, err := ctl.graves.ListAncestors(middleware.UserID(c), familyID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func (ctl *FamilyController) recordAudit(c *gin.Context, familyID string, action string, entityType string, entityID string, detail string) {
	if ctl.audit == nil {
		return
	}
	ctl.audit.Record(service.AuditEvent{
		UserID:     middleware.UserID(c),
		FamilyID:   familyID,
		Action:     action,
		EntityType: entityType,
		EntityID:   entityID,
		RequestID:  middleware.GetRequestID(c),
		IP:         c.ClientIP(),
		UserAgent:  c.Request.UserAgent(),
		Detail:     detail,
	})
}

func (ctl *FamilyController) OfflinePacket(c *gin.Context) {
	familyID := familyIDFromRequest(c)
	result, err := ctl.offline.GetFamilyPacket(middleware.UserID(c), familyID)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, result)
}

func familyIDFromRequest(c *gin.Context) string {
	for _, key := range []string{"family_id", "familyId"} {
		if value := strings.TrimSpace(c.Param(key)); value != "" {
			return value
		}
		if value := strings.TrimSpace(c.Query(key)); value != "" {
			return value
		}
	}
	return ""
}
