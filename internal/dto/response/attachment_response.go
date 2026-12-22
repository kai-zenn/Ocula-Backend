package response

import (
	"time"

	"github.com/google/uuid"
)

// AttachmentResponse merepresentasikan metadata lampiran materi yang dikirim ke client.
// Isi file tidak termasuk. Unduhan dilakukan lewat endpoint terpisah.
type AttachmentResponse struct {
	ID         uuid.UUID `json:"id"`
	MaterialID uuid.UUID `json:"material_id"`
	FileName   string    `json:"file_name"`
	FileType   string    `json:"file_type"`
	SizeBytes  int64     `json:"size_bytes"`
	CreatedAt  time.Time `json:"created_at"`
}
