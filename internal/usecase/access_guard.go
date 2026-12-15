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

// Helper Learning space, join space code, and enrollment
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

// Helper Content for Learning Space
func requireOwnedSubject(
	ctx context.Context,
	subjectRepo repository.ISubjectRepository,
	spaceRepo repository.ILearningSpaceRepository,
	p *response.Principal,
	subjectID uuid.UUID,
) (*entity.Subject, error) {
	subject, err := subjectRepo.FindByID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if _, err := requireOwnedSpace(ctx, spaceRepo, p, subject.LearningSpaceID); err != nil {
		return nil, err
	}

	return subject, nil
}

func requireOwnedTopic(
	ctx context.Context,
	topicRepo repository.ITopicRepository,
	subjectRepo repository.ISubjectRepository,
	spaceRepo repository.ILearningSpaceRepository,
	p *response.Principal,
	topicID uuid.UUID,
) (*entity.Topic, error) {
	topic, err := topicRepo.FindByID(ctx, topicID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if _, err := requireOwnedSubject(ctx, subjectRepo, spaceRepo, p, topic.SubjectID); err != nil {
		return nil, err
	}

	return topic, nil
}

// requireOwnedMaterial memastikan caller adalah TEACHER pemilik learning space induk dari material.
func requireOwnedMaterial(
	ctx context.Context,
	materialRepo repository.IMaterialRepository,
	topicRepo repository.ITopicRepository,
	subjectRepo repository.ISubjectRepository,
	spaceRepo repository.ILearningSpaceRepository,
	p *response.Principal,
	materialID uuid.UUID,
) (*entity.Material, error) {
	material, err := materialRepo.FindByID(ctx, materialID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if _, err := requireOwnedTopic(ctx, topicRepo, subjectRepo, spaceRepo, p, material.TopicID); err != nil {
		return nil, err
	}

	return material, nil
}

// materialSpaceID menelusuri material -> topic -> subject -> learning_space_id.
func materialSpaceID(
	ctx context.Context,
	materialRepo repository.IMaterialRepository,
	topicRepo repository.ITopicRepository,
	subjectRepo repository.ISubjectRepository,
	materialID uuid.UUID,
) (uuid.UUID, error) {
	material, err := materialRepo.FindByID(ctx, materialID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return uuid.Nil, apperr.NotFound()
		}
		return uuid.Nil, apperr.Internal(err)
	}

	topic, err := topicRepo.FindByID(ctx, material.TopicID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return uuid.Nil, apperr.NotFound()
		}
		return uuid.Nil, apperr.Internal(err)
	}

	subject, err := subjectRepo.FindByID(ctx, topic.SubjectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return uuid.Nil, apperr.NotFound()
		}
		return uuid.Nil, apperr.Internal(err)
	}

	return subject.LearningSpaceID, nil
}
