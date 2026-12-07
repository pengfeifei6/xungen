package service

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"github.com/local/pdd-detection-backend/internal/dto"
	"github.com/local/pdd-detection-backend/internal/model"
	"github.com/local/pdd-detection-backend/internal/repository"
)

type OfflineService struct {
	repo     *repository.Repository
	families *FamilyService
	graves   *GraveService
	version  string
}

func NewOfflineService(repo *repository.Repository, families *FamilyService, graves *GraveService) *OfflineService {
	return &OfflineService{
		repo:     repo,
		families: families,
		graves:   graves,
		version:  "1.0.0",
	}
}

func (s *OfflineService) GetFamilyPacket(userID uint64, familyID string) (*dto.OfflinePacketDTO, error) {
	member, err := s.families.RequireMember(userID, familyID)
	if err != nil {
		return nil, err
	}

	family, err := s.repo.FindFamilyByID(familyID)
	if err != nil {
		return nil, err
	}
	if family == nil {
		return nil, ErrNotFound
	}

	ancestors, err := s.graves.ListAncestors(userID, familyID)
	if err != nil {
		return nil, err
	}

	generatedAt := time.Now()
	packet := &dto.OfflinePacketDTO{
		Family:      dto.FamilyFromModel(*family, member.Role),
		Ancestors:   ancestors,
		Media:       collectPacketMedia(ancestors),
		Version:     s.version,
		GeneratedAt: dto.FormatTime(generatedAt),
		UpdatedAt:   dto.FormatTime(generatedAt),
	}
	packet.Hash = packetHash(packet.Family, packet.Ancestors)

	_ = s.repo.CreateOfflinePacket(&model.OfflinePacket{
		FamilyID:    familyID,
		Version:     s.version,
		DataHash:    packet.Hash,
		GeneratedAt: generatedAt,
	})

	return packet, nil
}

func collectPacketMedia(ancestors []dto.AncestorDTO) dto.MediaDTO {
	media := dto.MediaDTO{Images: []string{}}
	for _, ancestor := range ancestors {
		media.Images = append(media.Images, ancestor.Media.Images...)
		if media.Voice == "" && ancestor.Media.Voice != "" {
			media.Voice = ancestor.Media.Voice
		}
	}
	return media
}

func packetHash(family dto.FamilyDTO, ancestors []dto.AncestorDTO) string {
	payload, _ := json.Marshal(struct {
		Family    dto.FamilyDTO     `json:"family"`
		Ancestors []dto.AncestorDTO `json:"ancestors"`
	}{Family: family, Ancestors: ancestors})
	sum := sha256.Sum256(payload)
	return "sha256-" + hex.EncodeToString(sum[:])
}
