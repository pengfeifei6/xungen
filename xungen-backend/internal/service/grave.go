package service

import (
	"strings"
	"time"

	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/model"
	"github.com/local/pdd-detection-backend/internal/repository"
	randutil "github.com/local/pdd-detection-backend/pkg/crypto"
)

type GraveService struct {
	repo     *repository.Repository
	families *FamilyService
}

func NewGraveService(repo *repository.Repository, families *FamilyService) *GraveService {
	return &GraveService{
		repo:     repo,
		families: families,
	}
}

func (s *GraveService) ListAncestors(userID uint64, familyID string) ([]dto.AncestorDTO, error) {
	if _, err := s.families.RequireMember(userID, familyID); err != nil {
		return nil, err
	}

	ancestors, err := s.repo.ListAncestorsByFamily(familyID)
	if err != nil {
		return nil, err
	}

	result := make([]dto.AncestorDTO, 0, len(ancestors))
	for _, ancestor := range ancestors {
		result = append(result, dto.AncestorFromModel(ancestor))
	}
	return result, nil
}

func (s *GraveService) Create(userID uint64, req dto.CreateGraveRequest) (*dto.AncestorDTO, error) {
	req.FamilyID = strings.TrimSpace(req.FamilyID)
	req.ClientRequestID = strings.TrimSpace(req.ClientRequestID)
	req.AncestorName = strings.TrimSpace(req.AncestorName)
	req.LifeSummary = strings.TrimSpace(req.LifeSummary)
	if req.FamilyID == "" || req.AncestorName == "" {
		return nil, ErrBadRequest
	}
	if len(req.ClientRequestID) > 80 {
		return nil, ErrBadRequest
	}
	if req.Grave.Latitude < -90 || req.Grave.Latitude > 90 || req.Grave.Longitude < -180 || req.Grave.Longitude > 180 {
		return nil, ErrBadRequest
	}
	if _, err := s.families.RequireMember(userID, req.FamilyID); err != nil {
		return nil, err
	}
	if req.ClientRequestID != "" {
		existing, err := s.repo.FindAncestorByClientRequestID(req.FamilyID, userID, req.ClientRequestID)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			result := dto.AncestorFromModel(*existing)
			return &result, nil
		}
	}

	ancestorID, err := randutil.Hex(8)
	if err != nil {
		return nil, err
	}

	var lockedAt *time.Time
	if req.Grave.LockedAt != "" {
		parsed, err := time.Parse(time.RFC3339, req.Grave.LockedAt)
		if err != nil {
			parsed, err = time.Parse("2006-01-02T15:04:05.000Z", req.Grave.LockedAt)
			if err != nil {
				return nil, ErrBadRequest
			}
		}
		lockedAt = &parsed
	} else {
		now := time.Now()
		lockedAt = &now
	}

	ancestor := &model.Ancestor{
		ID:              "ancestor_" + ancestorID,
		FamilyID:        req.FamilyID,
		Name:            req.AncestorName,
		BirthYear:       strings.TrimSpace(req.BirthYear),
		DeathYear:       strings.TrimSpace(req.DeathYear),
		LifeSummary:     req.LifeSummary,
		CreatedBy:       userID,
		ClientRequestID: req.ClientRequestID,
	}
	grave := &model.Grave{
		Latitude:  req.Grave.Latitude,
		Longitude: req.Grave.Longitude,
		Altitude:  req.Grave.Altitude,
		Accuracy:  req.Grave.Accuracy,
		LockedAt:  lockedAt,
	}
	media := buildMedia(req.Media)

	if err := s.repo.CreateAncestorWithDetails(ancestor, grave, media); err != nil {
		return nil, err
	}

	created, err := s.repo.FindAncestorByID(ancestor.ID)
	if err != nil {
		return nil, err
	}
	if created == nil {
		return nil, ErrNotFound
	}
	result := dto.AncestorFromModel(*created)
	return &result, nil
}

func buildMedia(media dto.MediaDTO) []model.AncestorMedia {
	items := make([]model.AncestorMedia, 0, len(media.Images)+1)
	for index, url := range media.Images {
		url = strings.TrimSpace(url)
		if url == "" {
			continue
		}
		items = append(items, model.AncestorMedia{
			Type:      "image",
			URL:       url,
			SortOrder: index,
		})
	}
	if strings.TrimSpace(media.Voice) != "" {
		items = append(items, model.AncestorMedia{
			Type:      "voice",
			URL:       strings.TrimSpace(media.Voice),
			SortOrder: len(items),
		})
	}
	return items
}
