package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/repository"
)

func requireOwnedSpace(ctx context.Context,
	spaceRepo repository.ILearningSpaceRepository, p *response.Principal, spaceID uuid.UUID) (*entity.LearningSpace, error) {
	if p == nil || p.Role != entity.RoleTeacher {
		return nil, apperr.Forbidden()
	}

	space, err := spaceRepo.FindByID(ctx, spaceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if space.TeacherAccountID != p.UserID {
		return nil, apperr.Forbidden()
	}

	return space, nil
}

func requireActiveEnrollment(ctx context.Context, repo repository.IEnrollmentRepository, p *response.Principal, spaceID uuid.UUID) (*entity.Enrollment, error) {
	if p == nil || p.Role != entity.RoleStudent {
		return nil, apperr.Forbidden()
	}

	enrollment, err := repo.FindActiveByStudentAndSpace(ctx, p.UserID, spaceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	return enrollment, nil
}

func requireOwnedEnrollment(ctx context.Context, repo repository.IEnrollmentRepository, p *response.Principal, enrollmentID uuid.UUID) (*entity.Enrollment, error) {
	if p == nil || p.Role != entity.RoleStudent {
		return nil, apperr.Forbidden()
	}

	enrollment, err := repo.FindByID(ctx, enrollmentID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if enrollment.StudentAccountID != p.UserID {
		return nil, apperr.NotFound()
	}

	return enrollment, nil
}
