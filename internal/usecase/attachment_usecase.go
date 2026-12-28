package usecase

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/documentconverter"
	"ocula-backend/internal/pkgs/filestorage"
	"ocula-backend/internal/repository"
)

const (
	materialStatusDraft     = "DRAFT"
	materialStatusPublished = "PUBLISHED"

	// sniffBytes adalah jumlah byte awal yang dibaca untuk memeriksa tanda file (magic bytes).
	sniffBytes = 512

	// maxAttachmentNameRunes adalah batas panjang nama file asli, sesuai kolom original_name (varchar 255).
	maxAttachmentNameRunes = 255
)

// attachmentType menyimpan tanda file dan tipe MIME untuk setiap ekstensi yang diizinkan.
type attachmentType struct {
	mimeType string
	magic    []byte
}

// attachmentTypes adalah daftar ekstensi yang diizinkan. DOCX dan PPTX adalah container ZIP.
var attachmentTypes = map[string]attachmentType{
	"pdf": {
		mimeType: "application/pdf",
		magic:    []byte("%PDF-"),
	},
	"docx": {
		mimeType: "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
		magic:    []byte("PK\x03\x04"),
	},
	"pptx": {
		mimeType: "application/vnd.openxmlformats-officedocument.presentationml.presentation",
		magic:    []byte("PK\x03\x04"),
	},
}

// IAttachmentUsecase mendefinisikan operasi bisnis lampiran materi untuk guru dan siswa.
type IAttachmentUsecase interface {
	Upload(ctx context.Context, p *response.Principal, materialID uuid.UUID, in UploadInput) (*response.AttachmentResponse, error)
	ListTeacher(ctx context.Context, p *response.Principal, materialID uuid.UUID) ([]response.AttachmentResponse, error)
	Delete(ctx context.Context, p *response.Principal, attachmentID uuid.UUID) error
	ListStudent(ctx context.Context, p *response.Principal, materialID uuid.UUID) ([]response.AttachmentResponse, error)
	OpenForStudent(ctx context.Context, p *response.Principal, attachmentID uuid.UUID) (*DownloadFile, error)
	OpenForTeacher(ctx context.Context, p *response.Principal, attachmentID uuid.UUID) (*DownloadFile, error)
}

// UploadInput berisi data file yang diunggah dari lapisan HTTP.
type UploadInput struct {
	OriginalName string
	SizeBytes    int64
	Content      io.Reader
}

// DownloadFile berisi metadata lampiran dan aliran isi file. Pemanggil wajib menutup Content.
type DownloadFile struct {
	Attachment *entity.MaterialAttachment
	Content    io.ReadCloser
}

// DocumentConverter mengubah dokumen Office menjadi PDF.
type DocumentConverter = documentconverter.Converter

// AttachmentUsecase mengimplementasikan IAttachmentUsecase.
type AttachmentUsecase struct {
	attachments    repository.IMaterialAttachmentRepository
	materialRepo   repository.IMaterialRepository
	topicRepo      repository.ITopicRepository
	subjectRepo    repository.ISubjectRepository
	spaceRepo      repository.ILearningSpaceRepository
	enrollmentRepo repository.IEnrollmentRepository
	storage        filestorage.IFileStorage
	converter      DocumentConverter
	maxBytes       int64
	maxCount       int
}

// NewAttachmentUsecase membuat usecase lampiran materi.
// converters bersifat variadic agar pemanggil lama (termasuk test) tetap kompatibel.
func NewAttachmentUsecase(
	attachments repository.IMaterialAttachmentRepository,
	materialRepo repository.IMaterialRepository,
	topicRepo repository.ITopicRepository,
	subjectRepo repository.ISubjectRepository,
	spaceRepo repository.ILearningSpaceRepository,
	enrollmentRepo repository.IEnrollmentRepository,
	storage filestorage.IFileStorage,
	maxBytes int64,
	maxCount int,
	converters ...DocumentConverter,
) IAttachmentUsecase {
	var converter DocumentConverter
	if len(converters) > 0 {
		converter = converters[0]
	}
	return &AttachmentUsecase{
		attachments:    attachments,
		materialRepo:   materialRepo,
		topicRepo:      topicRepo,
		subjectRepo:    subjectRepo,
		spaceRepo:      spaceRepo,
		enrollmentRepo: enrollmentRepo,
		storage:        storage,
		converter:      converter,
		maxBytes:       maxBytes,
		maxCount:       maxCount,
	}
}

var _ IAttachmentUsecase = (*AttachmentUsecase)(nil)

// Upload memvalidasi file lalu menyimpannya sebagai lampiran materi berstatus DRAFT milik guru.
func (u *AttachmentUsecase) Upload(ctx context.Context, p *response.Principal, materialID uuid.UUID, in UploadInput) (*response.AttachmentResponse, error) {
	material, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, materialID)
	if err != nil {
		return nil, err
	}
	if material.PublicationStatus != materialStatusDraft {
		return nil, apperr.Conflict("lampiran hanya bisa diubah saat materi masih DRAFT")
	}

	total, err := u.attachments.CountByMaterialID(ctx, materialID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if total >= int64(u.maxCount) {
		return nil, apperr.Conflict("jumlah lampiran pada materi ini sudah mencapai batas")
	}

	if in.SizeBytes <= 0 {
		return nil, apperr.BadRequest("file tidak boleh kosong", apperr.Detail{Field: "file", Reason: "empty"})
	}
	if in.SizeBytes > u.maxBytes {
		return nil, apperr.PayloadTooLarge()
	}

	name, ext := normalizeAttachmentName(in.OriginalName)
	spec, ok := attachmentTypes[ext]
	if !ok {
		return nil, apperr.BadRequest("tipe file tidak didukung. Gunakan PDF, DOCX, atau PPTX", apperr.Detail{Field: "file", Reason: "unsupported_type"})
	}

	// Buffer dibatasi maxBytes+1 agar pemeriksaan ukuran tidak bergantung pada header multipart.
	source, err := io.ReadAll(io.LimitReader(in.Content, u.maxBytes+1))
	if err != nil {
		return nil, apperr.BadRequest("file tidak dapat dibaca", apperr.Detail{Field: "file", Reason: "unreadable"})
	}
	if int64(len(source)) > u.maxBytes {
		return nil, apperr.PayloadTooLarge()
	}
	if !bytes.HasPrefix(source, spec.magic) {
		return nil, apperr.BadRequest("isi file tidak sesuai dengan tipe ekstensinya", apperr.Detail{Field: "file", Reason: "content_mismatch"})
	}

	var previewPDF []byte
	if isOfficeDocument(ext) && u.converter != nil {
		var warnings string
		previewPDF, warnings, err = u.converter.ConvertToPDF(ctx, name, source, u.maxBytes)
		if errors.Is(err, documentconverter.ErrOutputTooLarge) {
			return nil, apperr.PayloadTooLarge()
		}
		if err != nil {
			slog.Error("konversi lampiran Office ke PDF gagal", "file_extension", ext, "error", err)
			return nil, apperr.Internal(err)
		}
		if strings.TrimSpace(warnings) != "" {
			slog.Warn("konversi Office menghasilkan peringatan tata letak", "file_name", name, "warnings", warnings)
		}
	}

	attachmentID := uuid.New()
	storageKey := fmt.Sprintf("materials/%s/%s.%s", materialID, attachmentID, ext)

	size, err := u.storage.Save(ctx, storageKey, bytes.NewReader(source))
	if err != nil {
		if errors.Is(err, filestorage.ErrFileTooLarge) {
			return nil, apperr.PayloadTooLarge()
		}
		return nil, apperr.Internal(err)
	}

	previewKey := ""
	if len(previewPDF) > 0 {
		previewKey = previewStorageKey(storageKey)
		if _, err := u.storage.Save(ctx, previewKey, bytes.NewReader(previewPDF)); err != nil {
			if delErr := u.storage.Delete(ctx, storageKey); delErr != nil {
				slog.Warn("file sumber gagal dibersihkan setelah penyimpanan PDF gagal", "storage_key", storageKey, "error", delErr)
			}
			if errors.Is(err, filestorage.ErrFileTooLarge) {
				return nil, apperr.PayloadTooLarge()
			}
			return nil, apperr.Internal(err)
		}
	}

	row := &entity.MaterialAttachment{
		ID:                  attachmentID,
		MaterialID:          materialID,
		OriginalName:        name,
		FileExtension:       ext,
		MimeType:            spec.mimeType,
		SizeBytes:           size,
		StorageKey:          storageKey,
		UploadedByAccountID: p.UserID,
	}
	if err := u.attachments.Create(ctx, row); err != nil {
		if delErr := u.storage.Delete(ctx, storageKey); delErr != nil {
			slog.Warn("file lampiran yatim tidak terhapus", "storage_key", storageKey, "error", delErr)
		}
		if previewKey != "" {
			if delErr := u.storage.Delete(ctx, previewKey); delErr != nil {
				slog.Warn("file pratinjau yatim tidak terhapus", "storage_key", previewKey, "error", delErr)
			}
		}
		return nil, apperr.Internal(err)
	}

	resp := toAttachmentResponse(row)
	return &resp, nil
}

// ListTeacher mengembalikan daftar lampiran materi milik guru.
func (u *AttachmentUsecase) ListTeacher(ctx context.Context, p *response.Principal, materialID uuid.UUID) ([]response.AttachmentResponse, error) {
	if _, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, materialID); err != nil {
		return nil, err
	}
	return u.list(ctx, materialID)
}

// Delete menghapus lampiran dari materi DRAFT milik guru. File di disk dihapus setelah metadata berhasil dihapus.
func (u *AttachmentUsecase) Delete(ctx context.Context, p *response.Principal, attachmentID uuid.UUID) error {
	att, err := u.findAttachment(ctx, attachmentID)
	if err != nil {
		return err
	}
	material, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, att.MaterialID)
	if err != nil {
		return err
	}
	if material.PublicationStatus != materialStatusDraft {
		return apperr.Conflict("lampiran hanya bisa dihapus saat materi masih DRAFT")
	}

	if err := u.attachments.Delete(ctx, attachmentID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.NotFound()
		}
		return apperr.Internal(err)
	}
	if err := u.storage.Delete(ctx, att.StorageKey); err != nil {
		slog.Warn("file lampiran tidak terhapus dari storage", "storage_key", att.StorageKey, "error", err)
	}
	if isOfficeDocument(att.FileExtension) {
		previewKey := previewStorageKey(att.StorageKey)
		if err := u.storage.Delete(ctx, previewKey); err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.Warn("file pratinjau tidak terhapus dari storage", "storage_key", previewKey, "error", err)
		}
	}
	return nil
}

// ListStudent mengembalikan daftar lampiran untuk siswa aktif, hanya jika materi sudah terbit.
func (u *AttachmentUsecase) ListStudent(ctx context.Context, p *response.Principal, materialID uuid.UUID) ([]response.AttachmentResponse, error) {
	if err := u.requirePublishedForStudent(ctx, p, materialID); err != nil {
		return nil, err
	}
	items, err := u.list(ctx, materialID)
	if err != nil {
		return nil, err
	}
	// Metadata siswa mengikuti format yang benar-benar diunduh: PDF untuk dokumen Office.
	if u.converter != nil {
		for i := range items {
			if isOfficeDocument(items[i].FileType) {
				items[i].FileName = previewFileName(items[i].FileName)
				items[i].FileType = "pdf"
			}
		}
	}
	return items, nil
}

// OpenForStudent membuka file untuk siswa aktif yang materinya sudah terbit.
func (u *AttachmentUsecase) OpenForStudent(ctx context.Context, p *response.Principal, attachmentID uuid.UUID) (*DownloadFile, error) {
	att, err := u.findAttachment(ctx, attachmentID)
	if err != nil {
		return nil, err
	}
	if err := u.requirePublishedForStudent(ctx, p, att.MaterialID); err != nil {
		return nil, err
	}
	if isOfficeDocument(att.FileExtension) && u.converter != nil {
		return u.openPreviewPDF(ctx, att)
	}
	return u.open(ctx, att)
}

// OpenForTeacher membuka file untuk guru pemilik materi, termasuk saat materi masih DRAFT.
func (u *AttachmentUsecase) OpenForTeacher(ctx context.Context, p *response.Principal, attachmentID uuid.UUID) (*DownloadFile, error) {
	att, err := u.findAttachment(ctx, attachmentID)
	if err != nil {
		return nil, err
	}
	if _, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, att.MaterialID); err != nil {
		return nil, err
	}
	return u.open(ctx, att)
}

// requirePublishedForStudent memastikan siswa punya enrollment aktif di ruang materi dan materi sudah terbit.
func (u *AttachmentUsecase) requirePublishedForStudent(ctx context.Context, p *response.Principal, materialID uuid.UUID) error {
	spaceID, err := materialSpaceID(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, materialID)
	if err != nil {
		return err
	}
	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, spaceID); err != nil {
		return err
	}
	material, err := u.materialRepo.FindByID(ctx, materialID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.NotFound()
		}
		return apperr.Internal(err)
	}
	if material.PublicationStatus != materialStatusPublished {
		return apperr.NotFound()
	}
	return nil
}

func (u *AttachmentUsecase) findAttachment(ctx context.Context, id uuid.UUID) (*entity.MaterialAttachment, error) {
	att, err := u.attachments.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	return att, nil
}

func (u *AttachmentUsecase) list(ctx context.Context, materialID uuid.UUID) ([]response.AttachmentResponse, error) {
	rows, err := u.attachments.ListByMaterialID(ctx, materialID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	out := make([]response.AttachmentResponse, 0, len(rows))
	for i := range rows {
		out = append(out, toAttachmentResponse(&rows[i]))
	}
	return out, nil
}

func (u *AttachmentUsecase) open(ctx context.Context, att *entity.MaterialAttachment) (*DownloadFile, error) {
	rc, err := u.storage.Open(ctx, att.StorageKey)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			// Data ada di database tetapi file hilang dari disk. Kondisi ini perlu dipantau.
			slog.Error("file lampiran hilang dari disk", "attachment_id", att.ID, "storage_key", att.StorageKey)
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	return &DownloadFile{Attachment: att, Content: rc}, nil
}

func (u *AttachmentUsecase) openPreviewPDF(ctx context.Context, att *entity.MaterialAttachment) (*DownloadFile, error) {
	previewKey := previewStorageKey(att.StorageKey)
	rc, err := u.storage.Open(ctx, previewKey)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			slog.Error("PDF pratinjau lampiran tidak ditemukan; unggah ulang file Office setelah konverter aktif", "attachment_id", att.ID, "storage_key", previewKey)
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	previewMeta := *att
	previewMeta.OriginalName = previewFileName(att.OriginalName)
	previewMeta.FileExtension = "pdf"
	previewMeta.MimeType = "application/pdf"
	// Ukuran PDF tidak disimpan di database; Content-Length sengaja tidak dikirim.
	previewMeta.SizeBytes = 0
	return &DownloadFile{Attachment: &previewMeta, Content: rc}, nil
}

func isOfficeDocument(ext string) bool {
	return ext == "docx" || ext == "pptx"
}

func previewStorageKey(storageKey string) string {
	return storageKey + ".preview.pdf"
}

func previewFileName(originalName string) string {
	return strings.TrimSuffix(originalName, path.Ext(originalName)) + ".pdf"
}

// normalizeAttachmentName membersihkan nama file asli. Mengembalikan nama aman dan ekstensi dalam huruf kecil.
// Jika ekstensi tidak termasuk daftar yang diizinkan, ekstensi yang dikembalikan kosong.
func normalizeAttachmentName(raw string) (string, string) {
	name := strings.ReplaceAll(raw, `\`, "/")
	name = path.Base(name)
	if name == "." || name == "/" {
		name = ""
	}
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)

	ext := strings.TrimPrefix(strings.ToLower(path.Ext(name)), ".")
	if _, ok := attachmentTypes[ext]; !ok {
		return "", ""
	}

	stem := strings.TrimSpace(strings.TrimSuffix(name, path.Ext(name)))
	// Ekstensi yang diizinkan maksimal 4 karakter, jadi batas stem selalu positif.
	maxStem := maxAttachmentNameRunes - utf8.RuneCountInString(ext) - 1
	if utf8.RuneCountInString(stem) > maxStem {
		stem = string([]rune(stem)[:maxStem])
	}
	if stem == "" {
		stem = "lampiran"
	}
	return stem + "." + ext, ext
}

func toAttachmentResponse(a *entity.MaterialAttachment) response.AttachmentResponse {
	return response.AttachmentResponse{
		ID:         a.ID,
		MaterialID: a.MaterialID,
		FileName:   a.OriginalName,
		FileType:   a.FileExtension,
		SizeBytes:  a.SizeBytes,
		CreatedAt:  a.CreatedAt.UTC(),
	}
}
