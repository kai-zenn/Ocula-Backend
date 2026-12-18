package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/request"
	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/repository"
)

// IEnrollmentUsecase mendefinisikan operasi bisnis keikutsertaan siswa pada ruang belajar.
type IEnrollmentUsecase interface {
	Join(ctx context.Context, p *response.Principal, req request.JoinLearningSpaceRequest) (*response.EnrollmentResponse, error)
	ListMine(ctx context.Context, p *response.Principal) ([]response.EnrollmentResponse, error)
	Leave(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID) (*response.EnrollmentResponse, error)
	ListBySpace(ctx context.Context, p *response.Principal, spaceID uuid.UUID) ([]response.EnrollmentResponse, error)
	Remove(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID) (*response.EnrollmentResponse, error)
}

// EnrollmentUsecase mengimplementasikan alur join kode undangan, keluar mandiri, dan pengelolaan anggota ruang belajar.
type EnrollmentUsecase struct {
	txManager      repository.TxManager
	spaceRepo      repository.ILearningSpaceRepository
	enrollmentRepo repository.IEnrollmentRepository
	now            func() time.Time
}

// NewEnrollmentUsecase membuat instance EnrollmentUsecase beserta dependensi transaksi dan repositorinya.
func NewEnrollmentUsecase(
	txManager repository.TxManager,
	spaceRepo repository.ILearningSpaceRepository,
	enrollmentRepo repository.IEnrollmentRepository,
	now ...func() time.Time,
) IEnrollmentUsecase {
	clock := time.Now
	if len(now) > 0 && now[0] != nil {
		clock = now[0]
	}
	return &EnrollmentUsecase{
		txManager:      txManager,
		spaceRepo:      spaceRepo,
		enrollmentRepo: enrollmentRepo,
		now:            func() time.Time { return clock().UTC() },
	}
}

var _ IEnrollmentUsecase = (*EnrollmentUsecase)(nil)

// Join memvalidasi kode undangan secara atomik, membuat enrollment ACTIVE, dan menambah counter pemakaian kode.
func (u *EnrollmentUsecase) Join(
	ctx context.Context,
	p *response.Principal,
	req request.JoinLearningSpaceRequest,
) (*response.EnrollmentResponse, error) {
	if p == nil || p.Role != entity.RoleStudent {
		return nil, apperr.Forbidden()
	}

	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if len(code) != 6 {
		return nil, apperr.BadRequest("kode undangan harus 6 karakter")
	}

	codeHash := hashCode(code)

	var created *entity.Enrollment
	err := u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		jc, err := r.JoinCodes.FindByCodeHashForUpdate(ctx, codeHash)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}

		now := u.now()
		if jc.RevokedAt != nil {
			return apperr.Conflict("kode undangan sudah dicabut")
		}
		if jc.ExpiresAt != nil && !now.Before(*jc.ExpiresAt) {
			return apperr.Conflict("kode undangan sudah kedaluwarsa")
		}
		if jc.MaxUses != nil && jc.UsageCount >= *jc.MaxUses {
			return apperr.Conflict("kode undangan sudah mencapai batas penggunaan")
		}

		space, err := r.LearningSpaces.FindByID(ctx, jc.LearningSpaceID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}
		if space.Status != "ACTIVE" {
			return apperr.Conflict("ruang belajar sudah diarsipkan")
		}

		latest, err := r.Enrollments.FindLatestByStudentAndSpace(ctx, p.UserID, space.ID)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		if latest != nil {
			switch latest.Status {
			case "ACTIVE":
				return apperr.Conflict("sudah tergabung dalam ruang belajar ini")
			case "REMOVED":
				return apperr.Conflict("tidak dapat bergabung kembali karena telah dikeluarkan dari ruang belajar ini")
			}
		}

		enrollment := &entity.Enrollment{
			ID:               uuid.New(),
			LearningSpaceID:  space.ID,
			StudentAccountID: p.UserID,
			JoinCodeID:       jc.ID,
			Status:           "ACTIVE",
			JoinedAt:         now,
			CreatedAt:        now,
		}

		if err := r.Enrollments.Create(ctx, enrollment); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return apperr.Conflict("sudah tergabung dalam ruang belajar ini")
			}
			return err
		}

		if err := r.JoinCodes.IncrementUsage(ctx, jc.ID); err != nil {
			return err
		}

		created = enrollment
		return nil
	})
	if err != nil {
		if appErr, ok := apperr.As(err); ok {
			return nil, appErr
		}
		return nil, apperr.Internal(err)
	}

	return toEnrollmentResponse(*created), nil
}

// ListMine mengambil seluruh riwayat keikutsertaan ruang belajar milik siswa yang sedang login.
func (u *EnrollmentUsecase) ListMine(ctx context.Context, p *response.Principal) ([]response.EnrollmentResponse, error) {
	if p == nil || p.Role != entity.RoleStudent {
		return nil, apperr.Forbidden()
	}

	enrollments, err := u.enrollmentRepo.ListByStudentID(ctx, p.UserID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.EnrollmentResponse, 0, len(enrollments))
	for _, e := range enrollments {
		res = append(res, *toEnrollmentResponse(e))
	}
	return res, nil
}

// Leave mengubah status enrollment aktif milik siswa menjadi LEFT.
func (u *EnrollmentUsecase) Leave(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
) (*response.EnrollmentResponse, error) {
	if p == nil || p.Role != entity.RoleStudent {
		return nil, apperr.Forbidden()
	}

	enrollment, err := u.enrollmentRepo.FindByID(ctx, enrollmentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if enrollment.StudentAccountID != p.UserID {
		return nil, apperr.NotFound()
	}
	if enrollment.Status != "ACTIVE" {
		return nil, apperr.Conflict("pendaftaran sudah tidak aktif")
	}

	now := u.now()
	if err := u.enrollmentRepo.UpdateStatus(ctx, enrollment.ID, "LEFT", now); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, apperr.Conflict("pendaftaran sudah tidak aktif")
		}
		return nil, apperr.Internal(err)
	}

	enrollment.Status = "LEFT"
	enrollment.EndedAt = &now
	return toEnrollmentResponse(*enrollment), nil
}

// ListBySpace mengambil daftar seluruh enrollment siswa dalam suatu ruang belajar milik guru.
func (u *EnrollmentUsecase) ListBySpace(
	ctx context.Context,
	p *response.Principal,
	spaceID uuid.UUID,
) ([]response.EnrollmentResponse, error) {
	if _, err := requireOwnedSpace(ctx, u.spaceRepo, p, spaceID); err != nil {
		return nil, err
	}

	enrollments, err := u.enrollmentRepo.ListByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.EnrollmentResponse, 0, len(enrollments))
	for _, e := range enrollments {
		res = append(res, *toEnrollmentResponse(e))
	}
	return res, nil
}

// Remove mengeluarkan siswa dari ruang belajar dengan mengubah status enrollment aktif menjadi REMOVED.
func (u *EnrollmentUsecase) Remove(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
) (*response.EnrollmentResponse, error) {
	enrollment, err := u.enrollmentRepo.FindByID(ctx, enrollmentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if _, err := requireOwnedSpace(ctx, u.spaceRepo, p, enrollment.LearningSpaceID); err != nil {
		return nil, err
	}
	if enrollment.Status != "ACTIVE" {
		return nil, apperr.Conflict("pendaftaran sudah tidak aktif")
	}

	now := u.now()
	if err := u.enrollmentRepo.UpdateStatus(ctx, enrollment.ID, "REMOVED", now); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, apperr.Conflict("pendaftaran sudah tidak aktif")
		}
		return nil, apperr.Internal(err)
	}

	enrollment.Status = "REMOVED"
	enrollment.EndedAt = &now
	return toEnrollmentResponse(*enrollment), nil
}

// toEnrollmentResponse memetakan entity Enrollment menjadi DTO EnrollmentResponse.
func toEnrollmentResponse(e entity.Enrollment) *response.EnrollmentResponse {
	return &response.EnrollmentResponse{
		ID:               e.ID,
		LearningSpaceID:  e.LearningSpaceID,
		StudentAccountID: e.StudentAccountID,
		JoinCodeID:       e.JoinCodeID,
		Status:           e.Status,
		JoinedAt:         e.JoinedAt,
		EndedAt:          e.EndedAt,
		CreatedAt:        e.CreatedAt,
	}
}
