package entity

import (
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role          string
	DisplayName   string
	Email         *string
	PasswordHash  *string
	GoogleSubject *string
	StudentCode   *string
	PINHash       *string
	Status        string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

func (Account) TableName() string { return "accounts" }

type ConsentRecord struct {
	ID                           uuid.UUID `gorm:"type:uuid;primaryKey"`
	LearnerAccountID             uuid.UUID `gorm:"type:uuid"`
	ConsentType                  string
	PolicyVersion                string
	ConsentingPersonName         string
	ConsentingPersonRelationship string
	ConsentMethod                string
	EvidenceReference            *string
	GrantedAt                    time.Time
	RevokedAt                    *time.Time
	CreatedAt                    time.Time
}

func (ConsentRecord) TableName() string { return "consent_records" }
