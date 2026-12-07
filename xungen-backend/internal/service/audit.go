package service

import (
	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/model"
	"github.com/local/pdd-detection-backend/internal/repository"
)

type AuditService struct {
	repo     *repository.Repository
	families *FamilyService
}

type AuditEvent struct {
	UserID     uint64
	FamilyID   string
	Action     string
	EntityType string
	EntityID   string
	RequestID  string
	IP         string
	UserAgent  string
	Detail     string
}

func NewAuditService(repo *repository.Repository, families *FamilyService) *AuditService {
	return &AuditService{repo: repo, families: families}
}

func (s *AuditService) Record(event AuditEvent) {
	if event.UserID == 0 || event.Action == "" || event.EntityType == "" {
		return
	}
	_ = s.repo.CreateAuditLog(&model.AuditLog{
		UserID:     event.UserID,
		FamilyID:   event.FamilyID,
		Action:     event.Action,
		EntityType: event.EntityType,
		EntityID:   event.EntityID,
		RequestID:  event.RequestID,
		IP:         event.IP,
		UserAgent:  event.UserAgent,
		Detail:     event.Detail,
	})
}

func (s *AuditService) ListFamilyLogs(userID uint64, familyID string, limit int) ([]dto.AuditLogDTO, error) {
	if _, err := s.families.RequireAdmin(userID, familyID); err != nil {
		return nil, err
	}

	logs, err := s.repo.ListAuditLogsByFamily(familyID, limit)
	if err != nil {
		return nil, err
	}
	result := make([]dto.AuditLogDTO, 0, len(logs))
	for _, log := range logs {
		result = append(result, dto.AuditLogFromModel(log))
	}
	return result, nil
}
