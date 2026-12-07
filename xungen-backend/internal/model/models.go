package model

import "time"

type User struct {
	ID           uint64 `gorm:"primaryKey"`
	OpenID       string `gorm:"size:128;uniqueIndex;not null"`
	UnionID      string `gorm:"size:128"`
	Username     string `gorm:"size:64;index"`
	PasswordHash string `gorm:"size:255"`
	Nickname     string `gorm:"size:80"`
	Avatar       string `gorm:"size:512"`
	Phone        string `gorm:"size:32"`
	Role         string `gorm:"size:20;not null;default:user"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Family struct {
	ID          string `gorm:"primaryKey;size:36"`
	Name        string `gorm:"size:120;not null"`
	InviteCode  string `gorm:"size:12;uniqueIndex;not null"`
	CreatorID   uint64 `gorm:"not null;index"`
	MemberCount uint   `gorm:"not null;default:1"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type FamilyMember struct {
	ID       uint64 `gorm:"primaryKey"`
	FamilyID string `gorm:"size:36;not null;uniqueIndex:idx_family_user"`
	UserID   uint64 `gorm:"not null;uniqueIndex:idx_family_user;index"`
	Role     string `gorm:"size:20;not null"`
	JoinedAt time.Time
	Family   Family `gorm:"foreignKey:FamilyID"`
	User     User   `gorm:"foreignKey:UserID"`
}

type Ancestor struct {
	ID              string `gorm:"primaryKey;size:36"`
	FamilyID        string `gorm:"size:36;not null;index"`
	Name            string `gorm:"size:120;not null"`
	BirthYear       string `gorm:"size:20"`
	DeathYear       string `gorm:"size:20"`
	LifeSummary     string `gorm:"type:text"`
	CreatedBy       uint64 `gorm:"not null;index"`
	ClientRequestID string `gorm:"size:80;index"`
	CreatedAt       time.Time
	UpdatedAt       time.Time
	Grave           *Grave          `gorm:"foreignKey:AncestorID"`
	Media           []AncestorMedia `gorm:"foreignKey:AncestorID"`
	Checkins        []GraveCheckin  `gorm:"foreignKey:AncestorID"`
}

type Grave struct {
	ID         uint64  `gorm:"primaryKey"`
	AncestorID string  `gorm:"size:36;not null;uniqueIndex"`
	Latitude   float64 `gorm:"not null"`
	Longitude  float64 `gorm:"not null"`
	Altitude   *float64
	Accuracy   *float64
	Address    string `gorm:"size:255"`
	LockedAt   *time.Time
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type GraveCheckin struct {
	ID            string `gorm:"primaryKey;size:36"`
	AncestorID    string `gorm:"size:36;not null;index"`
	FamilyID      string `gorm:"size:36;not null;index"`
	UserID        uint64 `gorm:"not null;index"`
	UserName      string `gorm:"size:80"`
	DistanceMeter *int
	Note          string `gorm:"type:text"`
	CreatedAt     time.Time
}

type AncestorMedia struct {
	ID         uint64 `gorm:"primaryKey"`
	AncestorID string `gorm:"size:36;not null;index"`
	Type       string `gorm:"size:20;not null"`
	URL        string `gorm:"size:1024;not null"`
	SortOrder  int    `gorm:"not null;default:0"`
	CreatedAt  time.Time
}

func (AncestorMedia) TableName() string {
	return "ancestor_media"
}

type OfflinePacket struct {
	ID          uint64 `gorm:"primaryKey"`
	FamilyID    string `gorm:"size:36;not null;index"`
	Version     string `gorm:"size:32;not null"`
	DataHash    string `gorm:"size:128;not null"`
	GeneratedAt time.Time
}

type AuditLog struct {
	ID         uint64 `gorm:"primaryKey"`
	UserID     uint64 `gorm:"not null;index"`
	FamilyID   string `gorm:"size:36;index"`
	Action     string `gorm:"size:64;not null;index"`
	EntityType string `gorm:"size:40;not null"`
	EntityID   string `gorm:"size:80;index"`
	RequestID  string `gorm:"size:64;index"`
	IP         string `gorm:"size:64"`
	UserAgent  string `gorm:"size:255"`
	Detail     string `gorm:"type:text"`
	CreatedAt  time.Time
}
