package dto

import (
	"time"

	"github.com/local/pdd-detection-backend/internal/model"
)

type LoginRequest struct {
	Code string `json:"code" binding:"required"`
}

type PasswordLoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type LoginResponse struct {
	Token string  `json:"token"`
	User  UserDTO `json:"user"`
}

type UserDTO struct {
	ID       uint64 `json:"id"`
	Username string `json:"username,omitempty"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
	OpenID   string `json:"openid,omitempty"`
	Role     string `json:"role,omitempty"`
}

type UpdateProfileRequest struct {
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type CreateFamilyRequest struct {
	Name string `json:"name" binding:"required"`
}

type JoinFamilyRequest struct {
	InviteCode      string `json:"inviteCode"`
	InviteCodeSnake string `json:"invite_code"`
}

type RemoveFamilyMemberRequest struct {
	FamilyID string `json:"familyId"`
	UserID   uint64 `json:"userId"`
}

func (r JoinFamilyRequest) Code() string {
	if r.InviteCode != "" {
		return r.InviteCode
	}
	return r.InviteCodeSnake
}

type FamilyDTO struct {
	ID           string `json:"id"`
	Name         string `json:"name"`
	InviteCode   string `json:"inviteCode"`
	Role         string `json:"role"`
	MemberCount  uint   `json:"memberCount"`
	UpdatedAt    string `json:"updatedAt,omitempty"`
	CloudVersion string `json:"cloudVersion,omitempty"`
}

type FamilyMemberDTO struct {
	UserID   uint64 `json:"userId"`
	Username string `json:"username,omitempty"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar,omitempty"`
	Role     string `json:"role"`
	JoinedAt string `json:"joinedAt"`
}

type GraveDTO struct {
	Latitude  float64  `json:"latitude"`
	Longitude float64  `json:"longitude"`
	Altitude  *float64 `json:"altitude,omitempty"`
	Accuracy  *float64 `json:"accuracy,omitempty"`
	Address   string   `json:"address,omitempty"`
	LockedAt  string   `json:"lockedAt,omitempty"`
}

type MediaDTO struct {
	Images []string `json:"images"`
	Voice  string   `json:"voice,omitempty"`
}

type GraveCheckinDTO struct {
	ID            string `json:"id"`
	UserName      string `json:"userName,omitempty"`
	DistanceMeter *int   `json:"distanceMeter,omitempty"`
	Note          string `json:"note,omitempty"`
	CreatedAt     string `json:"createdAt"`
}

type AncestorDTO struct {
	ID          string            `json:"id"`
	FamilyID    string            `json:"familyId"`
	Name        string            `json:"name"`
	BirthYear   string            `json:"birthYear,omitempty"`
	DeathYear   string            `json:"deathYear,omitempty"`
	LifeSummary string            `json:"lifeSummary"`
	Grave       *GraveDTO         `json:"grave,omitempty"`
	Media       MediaDTO          `json:"media"`
	Checkins    []GraveCheckinDTO `json:"checkins,omitempty"`
	UpdatedAt   string            `json:"updatedAt,omitempty"`
}

type CreateGraveRequest struct {
	ClientRequestID string   `json:"clientRequestId"`
	FamilyID        string   `json:"familyId"`
	AncestorName    string   `json:"ancestorName"`
	BirthYear       string   `json:"birthYear"`
	DeathYear       string   `json:"deathYear"`
	LifeSummary     string   `json:"lifeSummary"`
	Grave           GraveDTO `json:"grave"`
	Media           MediaDTO `json:"media"`
}

type UpdateGraveRequest struct {
	AncestorID   string   `json:"ancestorId"`
	FamilyID     string   `json:"familyId"`
	AncestorName string   `json:"ancestorName"`
	BirthYear    string   `json:"birthYear"`
	DeathYear    string   `json:"deathYear"`
	LifeSummary  string   `json:"lifeSummary"`
	Grave        GraveDTO `json:"grave"`
	Media        MediaDTO `json:"media"`
}

type DeleteGraveRequest struct {
	AncestorID string `json:"ancestorId"`
	FamilyID   string `json:"familyId"`
}

type CreateCheckinRequest struct {
	AncestorID    string `json:"ancestorId"`
	FamilyID      string `json:"familyId"`
	DistanceMeter *int   `json:"distanceMeter,omitempty"`
	Note          string `json:"note"`
}

type AuditLogDTO struct {
	ID         uint64 `json:"id"`
	UserID     uint64 `json:"userId"`
	FamilyID   string `json:"familyId,omitempty"`
	Action     string `json:"action"`
	EntityType string `json:"entityType"`
	EntityID   string `json:"entityId,omitempty"`
	RequestID  string `json:"requestId,omitempty"`
	Detail     string `json:"detail,omitempty"`
	CreatedAt  string `json:"createdAt"`
}

type OfflinePacketDTO struct {
	Family      FamilyDTO     `json:"family"`
	Ancestors   []AncestorDTO `json:"ancestors"`
	Media       MediaDTO      `json:"media,omitempty"`
	Version     string        `json:"version"`
	GeneratedAt string        `json:"generatedAt"`
	UpdatedAt   string        `json:"updatedAt"`
	Hash        string        `json:"hash"`
}

type OssSignRequest struct {
	Scene    string `json:"scene" binding:"required"`
	Filename string `json:"filename" binding:"required"`
}

type OssSignResponse struct {
	UploadURL   string            `json:"uploadUrl"`
	FileURL     string            `json:"fileUrl"`
	ResourceURL string            `json:"resourceUrl"`
	Headers     map[string]string `json:"headers"`
	FormData    map[string]string `json:"formData"`
}

func FormatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format("2006-01-02T15:04:05.000Z")
}

func UserFromModel(user *model.User, includeOpenID bool) UserDTO {
	dto := UserDTO{
		ID:       user.ID,
		Username: user.Username,
		Nickname: user.Nickname,
		Avatar:   user.Avatar,
		Role:     user.Role,
	}
	if includeOpenID {
		dto.OpenID = user.OpenID
	}
	return dto
}

func FamilyFromModel(family model.Family, role string) FamilyDTO {
	return FamilyDTO{
		ID:           family.ID,
		Name:         family.Name,
		InviteCode:   family.InviteCode,
		Role:         role,
		MemberCount:  family.MemberCount,
		UpdatedAt:    FormatTime(family.UpdatedAt),
		CloudVersion: FormatTime(family.UpdatedAt),
	}
}

func FamilyMemberFromModel(member model.FamilyMember) FamilyMemberDTO {
	return FamilyMemberDTO{
		UserID:   member.UserID,
		Username: member.User.Username,
		Nickname: member.User.Nickname,
		Avatar:   member.User.Avatar,
		Role:     member.Role,
		JoinedAt: FormatTime(member.JoinedAt),
	}
}

func AncestorFromModel(ancestor model.Ancestor) AncestorDTO {
	media := MediaDTO{Images: []string{}}
	for _, item := range ancestor.Media {
		switch item.Type {
		case "voice":
			if media.Voice == "" {
				media.Voice = item.URL
			}
		default:
			media.Images = append(media.Images, item.URL)
		}
	}

	var grave *GraveDTO
	if ancestor.Grave != nil {
		grave = &GraveDTO{
			Latitude:  ancestor.Grave.Latitude,
			Longitude: ancestor.Grave.Longitude,
			Altitude:  ancestor.Grave.Altitude,
			Accuracy:  ancestor.Grave.Accuracy,
			Address:   ancestor.Grave.Address,
		}
		if ancestor.Grave.LockedAt != nil {
			grave.LockedAt = FormatTime(*ancestor.Grave.LockedAt)
		}
	}

	checkins := make([]GraveCheckinDTO, 0, len(ancestor.Checkins))
	for _, item := range ancestor.Checkins {
		checkins = append(checkins, GraveCheckinFromModel(item))
	}

	return AncestorDTO{
		ID:          ancestor.ID,
		FamilyID:    ancestor.FamilyID,
		Name:        ancestor.Name,
		BirthYear:   ancestor.BirthYear,
		DeathYear:   ancestor.DeathYear,
		LifeSummary: ancestor.LifeSummary,
		Grave:       grave,
		Media:       media,
		Checkins:    checkins,
		UpdatedAt:   FormatTime(ancestor.UpdatedAt),
	}
}

func GraveCheckinFromModel(item model.GraveCheckin) GraveCheckinDTO {
	return GraveCheckinDTO{
		ID:            item.ID,
		UserName:      item.UserName,
		DistanceMeter: item.DistanceMeter,
		Note:          item.Note,
		CreatedAt:     FormatTime(item.CreatedAt),
	}
}

func AuditLogFromModel(log model.AuditLog) AuditLogDTO {
	return AuditLogDTO{
		ID:         log.ID,
		UserID:     log.UserID,
		FamilyID:   log.FamilyID,
		Action:     log.Action,
		EntityType: log.EntityType,
		EntityID:   log.EntityID,
		RequestID:  log.RequestID,
		Detail:     log.Detail,
		CreatedAt:  FormatTime(log.CreatedAt),
	}
}
