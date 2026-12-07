package repository

import (
	"errors"
	"strings"
	"time"

	"github.com/local/pdd-detection-backend/internal/model"
	"gorm.io/gorm"
)

type Repository struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) DB() *gorm.DB {
	return r.db
}

func (r *Repository) FindUserByOpenID(openid string) (*model.User, error) {
	var user model.User
	err := r.db.Where("open_id = ?", openid).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *Repository) FindUserByUsername(username string) (*model.User, error) {
	var user model.User
	err := r.db.Where("LOWER(username) = ?", strings.ToLower(username)).First(&user).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *Repository) FindUserByID(id uint64) (*model.User, error) {
	var user model.User
	err := r.db.First(&user, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &user, err
}

func (r *Repository) SaveUser(user *model.User) error {
	return r.db.Save(user).Error
}

func (r *Repository) InviteCodeExists(code string) (bool, error) {
	var count int64
	if err := r.db.Model(&model.Family{}).Where("invite_code = ?", code).Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) CreateFamilyWithAdmin(family *model.Family, member *model.FamilyMember) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(family).Error; err != nil {
			return err
		}
		return tx.Create(member).Error
	})
}

func (r *Repository) ListFamiliesByUser(userID uint64) ([]model.FamilyMember, error) {
	var members []model.FamilyMember
	err := r.db.Preload("Family").
		Where("user_id = ?", userID).
		Order("joined_at DESC").
		Find(&members).Error
	return members, err
}

func (r *Repository) FindFamilyByInviteCode(code string) (*model.Family, error) {
	var family model.Family
	err := r.db.Where("invite_code = ?", code).First(&family).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &family, err
}

func (r *Repository) FindFamilyByID(familyID string) (*model.Family, error) {
	var family model.Family
	err := r.db.Where("id = ?", familyID).First(&family).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &family, err
}

func (r *Repository) FindFamilyMember(familyID string, userID uint64) (*model.FamilyMember, error) {
	var member model.FamilyMember
	err := r.db.Preload("Family").
		Where("family_id = ? AND user_id = ?", familyID, userID).
		First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &member, err
}

func (r *Repository) ListFamilyMembers(familyID string) ([]model.FamilyMember, error) {
	var members []model.FamilyMember
	err := r.db.Preload("User").
		Where("family_id = ?", familyID).
		Order("joined_at ASC").
		Find(&members).Error
	return members, err
}

func (r *Repository) AddFamilyMember(familyID string, userID uint64, role string) (*model.FamilyMember, error) {
	member := &model.FamilyMember{
		FamilyID: familyID,
		UserID:   userID,
		Role:     role,
		JoinedAt: time.Now(),
	}

	err := r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(member).Error; err != nil {
			return err
		}
		return tx.Model(&model.Family{}).
			Where("id = ?", familyID).
			Update("member_count", gorm.Expr("member_count + 1")).Error
	})
	if err != nil {
		return nil, err
	}

	return r.FindFamilyMember(familyID, userID)
}

func (r *Repository) RemoveFamilyMember(familyID string, userID uint64) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("family_id = ? AND user_id = ?", familyID, userID).Delete(&model.FamilyMember{})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return tx.Model(&model.Family{}).
			Where("id = ? AND member_count > 0", familyID).
			Update("member_count", gorm.Expr("member_count - 1")).Error
	})
}

func (r *Repository) FindAncestorByClientRequestID(familyID string, userID uint64, clientRequestID string) (*model.Ancestor, error) {
	if strings.TrimSpace(clientRequestID) == "" {
		return nil, nil
	}
	var ancestor model.Ancestor
	err := r.db.Preload("Grave").Preload("Media", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, id ASC")
	}).Where("family_id = ? AND created_by = ? AND client_request_id = ?", familyID, userID, clientRequestID).
		First(&ancestor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ancestor, err
}

func (r *Repository) CreateAncestorWithDetails(ancestor *model.Ancestor, grave *model.Grave, media []model.AncestorMedia) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(ancestor).Error; err != nil {
			return err
		}
		if grave != nil {
			grave.AncestorID = ancestor.ID
			if err := tx.Create(grave).Error; err != nil {
				return err
			}
		}
		for i := range media {
			media[i].AncestorID = ancestor.ID
		}
		if len(media) > 0 {
			if err := tx.Create(&media).Error; err != nil {
				return err
			}
		}
		return tx.Model(&model.Family{}).
			Where("id = ?", ancestor.FamilyID).
			Update("updated_at", time.Now()).Error
	})
}

func (r *Repository) FindAncestorByID(ancestorID string) (*model.Ancestor, error) {
	var ancestor model.Ancestor
	err := r.db.Preload("Grave").Preload("Media", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, id ASC")
	}).Where("id = ?", ancestorID).First(&ancestor).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	return &ancestor, err
}

func (r *Repository) ListAncestorsByFamily(familyID string) ([]model.Ancestor, error) {
	var ancestors []model.Ancestor
	err := r.db.Preload("Grave").Preload("Media", func(db *gorm.DB) *gorm.DB {
		return db.Order("sort_order ASC, id ASC")
	}).Where("family_id = ?", familyID).
		Order("updated_at DESC").
		Find(&ancestors).Error
	return ancestors, err
}

func (r *Repository) CreateOfflinePacket(packet *model.OfflinePacket) error {
	return r.db.Create(packet).Error
}

func (r *Repository) CreateAuditLog(log *model.AuditLog) error {
	return r.db.Create(log).Error
}

func (r *Repository) ListAuditLogsByFamily(familyID string, limit int) ([]model.AuditLog, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}
	var logs []model.AuditLog
	err := r.db.Where("family_id = ?", familyID).
		Order("created_at DESC").
		Limit(limit).
		Find(&logs).Error
	return logs, err
}

func AutoMigrate(db *gorm.DB) error {
	return db.AutoMigrate(
		&model.User{},
		&model.Family{},
		&model.FamilyMember{},
		&model.Ancestor{},
		&model.Grave{},
		&model.AncestorMedia{},
		&model.OfflinePacket{},
		&model.AuditLog{},
	)
}
