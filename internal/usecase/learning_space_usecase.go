package usecase

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/request"
	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/repository"
)

// ILearningSpaceUsecase mendefinisikan operasi bisnis pengelolaan ruang belajar dan kode undangan.
type ILearningSpaceUsecase interface {
	Create(ctx context.Context, p *response.Principal, req request.CreateLearningSpaceRequest) (*response.LearningSpaceResponse, error)
	ListMine(ctx context.Context, p *response.Principal) ([]response.LearningSpaceResponse, error)
	GetByID(ctx context.Context, p *response.Principal, spaceID uuid.UUID) (*response.LearningSpaceResponse, error)
	Update(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.UpdateLearningSpaceRequest) (*response.LearningSpaceResponse, error)

	CreateJoinCode(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.CreateJoinCodeRequest) (*response.JoinCodeResponse, error)
	ListJoinCodes(ctx context.Context, p *response.Principal, spaceID uuid.UUID) ([]response.JoinCodeResponse, error)
	RevokeJoinCode(ctx context.Context, p *response.Principal, spaceID, codeID uuid.UUID) error
}

// LearningSpaceUsecase mengimplementasikan logika bisnis ruang belajar dan manajemen kode undangan.
type LearningSpaceUsecase struct {
	spaceRepo    repository.ILearningSpaceRepository
	joinCodeRepo repository.ISpaceJoinCodeRepository
}

// NewLearningSpaceUsecase membuat instance LearningSpaceUsecase beserta dependensi repositorinya.
func NewLearningSpaceUsecase(
	spaceRepo repository.ILearningSpaceRepository,
	joinCodeRepo repository.ISpaceJoinCodeRepository,
) ILearningSpaceUsecase {
	return &LearningSpaceUsecase{
		spaceRepo:    spaceRepo,
		joinCodeRepo: joinCodeRepo,
	}
}

var _ ILearningSpaceUsecase = (*LearningSpaceUsecase)(nil)

// Create membuat ruang belajar baru berstatus ACTIVE untuk guru yang sedang terautentikasi.
func (u *LearningSpaceUsecase) Create(ctx context.Context, p *response.Principal, req request.CreateLearningSpaceRequest) (*response.LearningSpaceResponse, error) {
	if p.Role != entity.RoleTeacher {
		return nil, apperr.Forbidden()
	}

	spaceName := strings.TrimSpace(req.Name)
	if spaceName == "" || len(spaceName) > 150 {
		return nil, apperr.BadRequest("nama ruang belajar tidak valid")
	}

	var desc *string
	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed != "" {
			desc = &trimmed
		}
	}

	now := time.Now().UTC()
	newSpace := &entity.LearningSpace{
		ID:               uuid.New(),
		TeacherAccountID: p.UserID,
		Name:             spaceName,
		Description:      desc,
		Status:           "ACTIVE",
		CreatedAt:        now,
		UpdatedAt:        now,
	}

	if err := u.spaceRepo.Create(ctx, newSpace); err != nil {
		return nil, apperr.Internal(err)
	}
	res := u.toLearningSpaceResponse(newSpace)
	return &res, nil
}

// ListMine mengambil daftar ruang belajar aktif yang dikelola guru atau diikuti siswa.
func (u *LearningSpaceUsecase) ListMine(ctx context.Context, p *response.Principal) ([]response.LearningSpaceResponse, error) {
	var spaces []entity.LearningSpace
	var err error

	switch p.Role {
	case entity.RoleTeacher:
		spaces, err = u.spaceRepo.ListByTeacherID(ctx, p.UserID)
	case entity.RoleStudent:
		spaces, err = u.spaceRepo.ListByStudentID(ctx, p.UserID)
	default:
		return nil, apperr.Forbidden()
	}

	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.LearningSpaceResponse, 0, len(spaces))
	for _, s := range spaces {
		item := u.toLearningSpaceResponse(&s)
		res = append(res, item)
	}

	return res, nil
}

// GetByID mengambil detail ruang belajar milik guru berdasarkan ID.
func (u *LearningSpaceUsecase) GetByID(ctx context.Context, p *response.Principal, spaceID uuid.UUID) (*response.LearningSpaceResponse, error) {
	space, err := u.findOwnedSpace(ctx, p, spaceID)
	if err != nil {
		return nil, err
	}
	res := u.toLearningSpaceResponse(space)
	return &res, nil
}

// Update memperbarui nama, deskripsi, atau status (ACTIVE/ARCHIVED) ruang belajar milik guru.
func (u *LearningSpaceUsecase) Update(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.UpdateLearningSpaceRequest) (*response.LearningSpaceResponse, error) {
	space, err := u.findOwnedSpace(ctx, p, spaceID)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		spaceName := strings.TrimSpace(*req.Name)
		if spaceName == "" || len(spaceName) > 150 {
			return nil, apperr.BadRequest("nama ruang belajar tidak valid")
		}
		space.Name = spaceName
	}

	if req.Description != nil {
		trimmed := strings.TrimSpace(*req.Description)
		if trimmed == "" {
			space.Description = nil
		} else {
			space.Description = &trimmed
		}
	}

	if req.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*req.Status))
		if status != "ACTIVE" && status != "ARCHIVED" {
			return nil, apperr.BadRequest("status hanya bisa ACTIVE atau ARCHIVED")
		}
		space.Status = status
	}

	space.UpdatedAt = time.Now().UTC()
	if err := u.spaceRepo.Update(ctx, space); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	res := u.toLearningSpaceResponse(space)
	return &res, nil
}

// CreateJoinCode membuat kode undangan acak 6 karakter dan menyimpan hash SHA-256-nya ke database.
func (u *LearningSpaceUsecase) CreateJoinCode(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.CreateJoinCodeRequest) (*response.JoinCodeResponse, error) {
	space, err := u.findOwnedSpace(ctx, p, spaceID)
	if err != nil {
		return nil, err
	}

	if space.Status != "ACTIVE" {
		return nil, apperr.BadRequest("ruang belajar sudah diarsipkan")
	}

	now := time.Now().UTC()
	if req.ExpiresAt != nil && !req.ExpiresAt.After(now) {
		return nil, apperr.BadRequest("waktu kedaluwarsa harus di masa depan")
	}
	if req.MaxUses != nil && *req.MaxUses <= 0 {
		return nil, apperr.BadRequest("batas penggunaan harus lebih dari 0")
	}

	plainCode, err := generateJoinCode(6)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	joinCode := &entity.SpaceJoinCode{
		ID:              uuid.New(),
		LearningSpaceID: space.ID,
		CodeHash:        hashCode(plainCode),
		ExpiresAt:       req.ExpiresAt,
		MaxUses:         req.MaxUses,
		UsageCount:      0,
		CreatedAt:       now,
	}

	if err := u.joinCodeRepo.Create(ctx, joinCode); err != nil {
		return nil, apperr.Internal(err)
	}

	res := toJoinCodeResponse(*joinCode)
	res.Code = plainCode

	return &res, nil
}

// ListJoinCodes mengambil seluruh daftar kode undangan yang pernah dibuat pada suatu ruang belajar.
func (u *LearningSpaceUsecase) ListJoinCodes(ctx context.Context, p *response.Principal, spaceID uuid.UUID) ([]response.JoinCodeResponse, error) {
	if _, err := u.findOwnedSpace(ctx, p, spaceID); err != nil {
		return nil, err
	}

	codes, err := u.joinCodeRepo.ListByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.JoinCodeResponse, 0, len(codes))
	for _, c := range codes {
		res = append(res, toJoinCodeResponse(c))
	}

	return res, nil
}

// RevokeJoinCode mencabut kode undangan yang masih aktif agar tidak dapat dipakai siswa lagi.
func (u *LearningSpaceUsecase) RevokeJoinCode(ctx context.Context, p *response.Principal, spaceID, codeID uuid.UUID) error {
	if _, err := u.findOwnedSpace(ctx, p, spaceID); err != nil {
		return err
	}

	code, err := u.joinCodeRepo.FindByID(ctx, codeID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.NotFound()
		}
		return apperr.Internal(err)
	}

	if code.LearningSpaceID != spaceID {
		return apperr.NotFound()
	}

	if code.RevokedAt != nil {
		return apperr.BadRequest("kode sudah dicabut")
	}

	if err := u.joinCodeRepo.Revoke(ctx, codeID, time.Now().UTC()); err != nil {
		return apperr.Internal(err)
	}

	return nil
}

// toLearningSpaceResponse memetakan entity LearningSpace menjadi DTO LearningSpaceResponse.
func (u *LearningSpaceUsecase) toLearningSpaceResponse(ls *entity.LearningSpace) response.LearningSpaceResponse {
	return response.LearningSpaceResponse{
		ID:               ls.ID,
		TeacherAccountID: ls.TeacherAccountID,
		Name:             ls.Name,
		Description:      ls.Description,
		Status:           ls.Status,
		CreatedAt:        ls.CreatedAt,
		UpdatedAt:        ls.UpdatedAt,
	}
}

// findOwnedSpace mendelegasikan pengecekan kepemilikan ruang belajar ke helper requireOwnedSpace.
func (u *LearningSpaceUsecase) findOwnedSpace(ctx context.Context, p *response.Principal, spaceID uuid.UUID) (*entity.LearningSpace, error) {
	return requireOwnedSpace(ctx, u.spaceRepo, p, spaceID)
}

// generateJoinCode menghasilkan string kode acak menggunakan crypto/rand tanpa karakter ambigu.
func generateJoinCode(length int) (string, error) {
	const charset = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	maxIdx := big.NewInt(int64(len(charset)))

	b := make([]byte, length)
	for i := range b {
		n, err := rand.Int(rand.Reader, maxIdx)
		if err != nil {
			return "", err
		}
		b[i] = charset[n.Int64()]
	}
	return string(b), nil
}

// hashCode menormalisasi kode undangan ke huruf kapital lalu menghitung hash SHA-256-nya.
func hashCode(plain string) string {
	normalized := strings.ToUpper(strings.TrimSpace(plain))
	sum := sha256.Sum256([]byte(normalized))
	return hex.EncodeToString(sum[:])
}

// toJoinCodeResponse memetakan entity SpaceJoinCode menjadi DTO JoinCodeResponse.
func toJoinCodeResponse(c entity.SpaceJoinCode) response.JoinCodeResponse {
	return response.JoinCodeResponse{
		ID:              c.ID,
		LearningSpaceID: c.LearningSpaceID,
		ExpiresAt:       c.ExpiresAt,
		MaxUses:         c.MaxUses,
		UsageCount:      c.UsageCount,
		RevokedAt:       c.RevokedAt,
		CreatedAt:       c.CreatedAt,
	}
}
