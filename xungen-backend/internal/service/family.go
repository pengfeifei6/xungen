package service

import (
	"strings"
	"time"

	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/model"
	"github.com/local/pdd-detection-backend/internal/repository"
	randutil "github.com/local/pdd-detection-backend/pkg/crypto"
)

type FamilyService struct {
	repo *repository.Repository
}

func NewFamilyService(repo *repository.Repository) *FamilyService {
	return &FamilyService{repo: repo}
}

func (s *FamilyService) List(userID uint64) ([]dto.FamilyDTO, error) {
	members, err := s.repo.ListFamiliesByUser(userID)
	if err != nil {
		return nil, err
	}

	items := make([]dto.FamilyDTO, 0, len(members))
	for _, member := range members {
		items = append(items, dto.FamilyFromModel(member.Family, member.Role))
	}
	return items, nil
}

func (s *FamilyService) Create(userID uint64, name string) (*dto.FamilyDTO, error) {
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 60 {
		return nil, ErrBadRequest
	}

	familyID, err := randutil.Hex(8)
	if err != nil {
		return nil, err
	}

	inviteCode, err := s.uniqueInviteCode()
	if err != nil {
		return nil, err
	}

	now := time.Now()
	family := &model.Family{
		ID:          "family_" + familyID,
		Name:        name,
		InviteCode:  inviteCode,
		CreatorID:   userID,
		MemberCount: 1,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
	member := &model.FamilyMember{
		FamilyID: family.ID,
		UserID:   userID,
		Role:     "admin",
		JoinedAt: now,
	}

	if err := s.repo.CreateFamilyWithAdmin(family, member); err != nil {
		return nil, err
	}

	result := dto.FamilyFromModel(*family, member.Role)
	return &result, nil
}

func (s *FamilyService) Join(userID uint64, code string) (*dto.FamilyDTO, error) {
	code = strings.ToUpper(strings.TrimSpace(code))
	if len(code) != 6 {
		return nil, ErrBadRequest
	}

	family, err := s.repo.FindFamilyByInviteCode(code)
	if err != nil {
		return nil, err
	}
	if family == nil {
		return nil, ErrNotFound
	}

	member, err := s.repo.FindFamilyMember(family.ID, userID)
	if err != nil {
		return nil, err
	}
	if member == nil {
		member, err = s.repo.AddFamilyMember(family.ID, userID, "member")
		if err != nil {
			return nil, err
		}
		family = &member.Family
	}

	result := dto.FamilyFromModel(*family, member.Role)
	return &result, nil
}

func (s *FamilyService) ListMembers(userID uint64, familyID string) ([]dto.FamilyMemberDTO, error) {
	if _, err := s.RequireMember(userID, familyID); err != nil {
		return nil, err
	}

	members, err := s.repo.ListFamilyMembers(familyID)
	if err != nil {
		return nil, err
	}
	result := make([]dto.FamilyMemberDTO, 0, len(members))
	for _, member := range members {
		result = append(result, dto.FamilyMemberFromModel(member))
	}
	return result, nil
}

func (s *FamilyService) RemoveMember(operatorID uint64, familyID string, targetUserID uint64) error {
	admin, err := s.RequireAdmin(operatorID, familyID)
	if err != nil {
		return err
	}
	if targetUserID == 0 || targetUserID == admin.UserID {
		return ErrBadRequest
	}

	target, err := s.repo.FindFamilyMember(familyID, targetUserID)
	if err != nil {
		return err
	}
	if target == nil {
		return ErrNotFound
	}
	if target.Role == "admin" {
		return ErrForbidden
	}
	return s.repo.RemoveFamilyMember(familyID, targetUserID)
}

func (s *FamilyService) RequireMember(userID uint64, familyID string) (*model.FamilyMember, error) {
	familyID = strings.TrimSpace(familyID)
	if familyID == "" {
		return nil, ErrBadRequest
	}

	member, err := s.repo.FindFamilyMember(familyID, userID)
	if err != nil {
		return nil, err
	}
	if member == nil {
		return nil, ErrForbidden
	}
	return member, nil
}

func (s *FamilyService) RequireAdmin(userID uint64, familyID string) (*model.FamilyMember, error) {
	member, err := s.RequireMember(userID, familyID)
	if err != nil {
		return nil, err
	}
	if member.Role != "admin" {
		return nil, ErrForbidden
	}
	return member, nil
}

func (s *FamilyService) uniqueInviteCode() (string, error) {
	for i := 0; i < 20; i++ {
		code, err := randutil.Code(6)
		if err != nil {
			return "", err
		}
		exists, err := s.repo.InviteCodeExists(code)
		if err != nil {
			return "", err
		}
		if !exists {
			return code, nil
		}
	}
	return "", ErrBadRequest
}
