package handler

import (
	"errors"
	"io"
	"log/slog"
	"mime"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"ocula-backend/internal/delivery/http/middleware"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/usecase"
)

// formOverheadBytes adalah ruang tambahan di luar isi file untuk boundary dan header multipart.
const formOverheadBytes = 64 << 10

// AttachmentHandler menangani endpoint lampiran materi untuk guru dan siswa.
type AttachmentHandler struct {
	attachments     usecase.IAttachmentUsecase
	maxUploadBytes  int64
	transferTimeout time.Duration
}

// NewAttachmentHandler membuat AttachmentHandler dengan batas unggah dan timeout transfer.
func NewAttachmentHandler(attachments usecase.IAttachmentUsecase, maxUploadBytes int64, transferTimeout time.Duration) *AttachmentHandler {
	if transferTimeout <= 0 {
		transferTimeout = 120 * time.Second
	}
	if maxUploadBytes <= 0 {
		maxUploadBytes = 10 << 20
	}
	return &AttachmentHandler{
		attachments:     attachments,
		maxUploadBytes:  maxUploadBytes,
		transferTimeout: transferTimeout,
	}
}

// Upload menerima file multipart pada field "file" dan menyimpannya sebagai lampiran materi milik guru.
func (h *AttachmentHandler) Upload(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	// Batas global dan deadline server bawaan tidak cukup untuk unggahan dan konversi dokumen.
	h.extendReadDeadline(c)
	h.extendWriteDeadline(c)
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, h.maxUploadBytes+formOverheadBytes)

	fileHeader, err := c.FormFile("file")
	if err != nil {
    slog.Warn("gagal membaca multipart file",
        "error", err,
        "content_type", c.GetHeader("Content-Type"),
        "content_length", c.Request.ContentLength,
    )
    response.Error(c, mapMultipartError(err))
    return
	}
	
	file, err := fileHeader.Open()
	if err != nil {
		response.Error(c, apperr.BadRequest("file tidak dapat dibuka", apperr.Detail{Field: "file", Reason: "unreadable"}))
		return
	}
	defer file.Close()

	result, err := h.attachments.Upload(c.Request.Context(), principal, materialID, usecase.UploadInput{
		OriginalName: fileHeader.Filename,
		SizeBytes:    fileHeader.Size,
		Content:      file,
	})
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusCreated, result)
}

// ListTeacher mengembalikan daftar lampiran materi milik guru.
func (h *AttachmentHandler) ListTeacher(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	list, err := h.attachments.ListTeacher(c.Request.Context(), principal, materialID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusOK, list)
}

// Delete menghapus lampiran dari materi DRAFT milik guru.
func (h *AttachmentHandler) Delete(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	attachmentID, ok := parseUUIDParam(c, "attachmentId")
	if !ok {
		return
	}

	if err := h.attachments.Delete(c.Request.Context(), principal, attachmentID); err != nil {
		response.Error(c, err)
		return
	}
	response.NoContent(c)
}

// DownloadTeacher mengunduh lampiran milik guru pemilik materi.
func (h *AttachmentHandler) DownloadTeacher(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	attachmentID, ok := parseUUIDParam(c, "attachmentId")
	if !ok {
		return
	}

	file, err := h.attachments.OpenForTeacher(c.Request.Context(), principal, attachmentID)
	if err != nil {
		response.Error(c, err)
		return
	}
	h.streamFile(c, file)
}

// ListStudent mengembalikan daftar lampiran untuk siswa aktif, hanya jika materi sudah terbit.
func (h *AttachmentHandler) ListStudent(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	list, err := h.attachments.ListStudent(c.Request.Context(), principal, materialID)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Data(c, http.StatusOK, list)
}

// DownloadStudent mengunduh lampiran untuk siswa aktif yang materinya sudah terbit.
func (h *AttachmentHandler) DownloadStudent(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	attachmentID, ok := parseUUIDParam(c, "attachmentId")
	if !ok {
		return
	}

	file, err := h.attachments.OpenForStudent(c.Request.Context(), principal, attachmentID)
	if err != nil {
		response.Error(c, err)
		return
	}
	h.streamFile(c, file)
}

// streamFile menulis header unduhan lalu menyalin isi file ke response.
// Dipanggil hanya setelah usecase berhasil, sehingga error JSON masih bisa dikirim sebelum ini.
func (h *AttachmentHandler) streamFile(c *gin.Context, file *usecase.DownloadFile) {
	defer file.Content.Close()

	h.extendWriteDeadline(c)

	meta := file.Attachment
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": meta.OriginalName})
	if disposition == "" {
		disposition = "attachment"
	}
	c.Header("Content-Type", meta.MimeType)
	c.Header("Content-Disposition", disposition)
	if meta.SizeBytes > 0 {
		c.Header("Content-Length", strconv.FormatInt(meta.SizeBytes, 10))
	}
	c.Status(http.StatusOK)

	if _, err := io.Copy(c.Writer, file.Content); err != nil {
		slog.Warn("unduhan lampiran terputus", "attachment_id", meta.ID, "error", err)
	}
}

// extendReadDeadline memberi waktu baca lebih panjang khusus untuk request ini.
// Jika server tidak mendukung deadline per request, kegagalan dicatat dan request tetap diproses.
func (h *AttachmentHandler) extendReadDeadline(c *gin.Context) {
	rc := http.NewResponseController(c.Writer)
	if err := rc.SetReadDeadline(time.Now().Add(h.transferTimeout)); err != nil {
		slog.Warn("deadline baca per request tidak dapat diatur", "error", err)
	}
}

// extendWriteDeadline memberi waktu tulis lebih panjang khusus untuk unduhan ini.
func (h *AttachmentHandler) extendWriteDeadline(c *gin.Context) {
	rc := http.NewResponseController(c.Writer)
	if err := rc.SetWriteDeadline(time.Now().Add(h.transferTimeout)); err != nil {
		slog.Warn("deadline tulis per request tidak dapat diatur", "error", err)
	}
}

// mapMultipartError memetakan error pembacaan form multipart ke apperr yang konsisten.
func mapMultipartError(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return apperr.PayloadTooLarge()
	}
	if errors.Is(err, http.ErrMissingFile) {
		return apperr.BadRequest("file wajib diunggah", apperr.Detail{Field: "file", Reason: "required"})
	}
	return apperr.BadRequest("form multipart tidak valid", apperr.Detail{Field: "file", Reason: "invalid_multipart"})
}
