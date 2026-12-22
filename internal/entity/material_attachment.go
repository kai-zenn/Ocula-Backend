package entity

import (
	"time"

	"github.com/google/uuid"
)

// MaterialAttachment merepresentasikan file sumber yang diunggah guru ke sebuah materi.
// Isi file tidak disimpan di database, hanya metadatanya.
type MaterialAttachment struct {
	ID                  uuid.UUID `gorm:"type:uuid;primaryKey"`
	MaterialID          uuid.UUID `gorm:"type:uuid"`
	OriginalName        string
	FileExtension       string
	MimeType            string
	SizeBytes           int64
	StorageKey          string
	UploadedByAccountID uuid.UUID `gorm:"type:uuid"`
	CreatedAt           time.Time
}

func (MaterialAttachment) TableName() string { return "material_attachments" }
