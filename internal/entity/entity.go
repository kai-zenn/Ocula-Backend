package entity

import (
	"time"

	"github.com/google/uuid"
)

const (
	OrgStatusActive    = "active"
	OrgStatusSuspended = "suspended"

	UserStatusActive    = "active"
	UserStatusSuspended = "suspended"
	UserStatusDisabled  = "disabled"

	MembershipStatusActive    = "active"
	MembershipStatusSuspended = "suspended"
	MembershipStatusRemoved   = "removed"

	StudentCodeStatusActive   = "active"
	StudentCodeStatusDisabled = "disabled"

	RoleTeacher  = "teacher"
	RoleStudent  = "student"
	RoleOrgAdmin = "org_admin"
)

type Organization struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey"`
	Name      string
	Slug      string
	Status    string
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (Organization) TableName() string { return "organizations" }

type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey"`
	DisplayName  string
	Email        *string
	PasswordHash string
	Status       string
	LastLoginAt  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (User) TableName() string { return "users" }

type OrganizationMembership struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid"`
	UserID         uuid.UUID `gorm:"type:uuid"`
	Role           string
	Status         string
	JoinedAt       time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (OrganizationMembership) TableName() string { return "organization_memberships" }

type StudentProfile struct {
	UserID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	AvatarID     *string
	AvatarConfig string `gorm:"type:jsonb"`
	GradeLabel   *string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (StudentProfile) TableName() string { return "student_profiles" }

type StudentCode struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	OrganizationID uuid.UUID `gorm:"type:uuid"`
	StudentUserID  uuid.UUID `gorm:"type:uuid"`
	Code           string
	Status         string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (StudentCode) TableName() string { return "student_codes" }

type AuthSession struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey"`
	FamilyID            uuid.UUID `gorm:"type:uuid"`
	UserID              uuid.UUID `gorm:"type:uuid"`
	RefreshTokenHash    string
	DeviceLabel         *string
	ExpiresAt           time.Time
	LastUsedAt          *time.Time
	RevokedAt           *time.Time
	ReplacedBySessionID *uuid.UUID `gorm:"type:uuid"`
	CreatedAt           time.Time
}

func (AuthSession) TableName() string { return "auth_sessions" }
