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

// IProgressUsecase mendefinisikan kontrak bisnis pelacakan progres belajar materi dan agregasi nilai kuis.
type IProgressUsecase interface {
	RecordMaterialProgress(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID, materialID uuid.UUID, req request.UpdateMaterialProgressRequest) (*response.MaterialProgressResponse, error)
	GetMaterialProgress(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID, materialID uuid.UUID) (*response.MaterialProgressResponse, error)
	GetStudentProgress(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID) (*response.StudentLearningProgressResponse, error)
	GetSpaceSummary(ctx context.Context, p *response.Principal, spaceID uuid.UUID) (*response.LearningSpaceProgressSummaryResponse, error)
	GetEnrollmentDetail(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID) (*response.TeacherLearningProgressResponse, error)
}

// ProgressUsecase mengimplementasikan pencatatan progres materi siswa dan laporan rekapitulasi untuk guru.
type ProgressUsecase struct {
	spaceRepo       repository.ILearningSpaceRepository
	enrollmentRepo  repository.IEnrollmentRepository
	subjectRepo     repository.ISubjectRepository
	topicRepo       repository.ITopicRepository
	materialRepo    repository.IMaterialRepository
	progressRepo    repository.IMaterialProgressRepository
	accountRepo     repository.IAccountRepository
	quizAttemptRepo repository.IQuizAttemptRepository
	quizOptionRepo  repository.IQuizOptionRepository
	now             func() time.Time
}

// NewProgressUsecase membuat instance ProgressUsecase dengan dependensi repository progres & kuis.
func NewProgressUsecase(
	spaceRepo repository.ILearningSpaceRepository,
	enrollmentRepo repository.IEnrollmentRepository,
	subjectRepo repository.ISubjectRepository,
	topicRepo repository.ITopicRepository,
	materialRepo repository.IMaterialRepository,
	progressRepo repository.IMaterialProgressRepository,
	accountRepo repository.IAccountRepository,
	quizAttemptRepo repository.IQuizAttemptRepository,
	quizOptionRepo repository.IQuizOptionRepository,
	now ...func() time.Time,
) IProgressUsecase {
	clock := time.Now
	if len(now) > 0 && now[0] != nil {
		clock = now[0]
	}
	return &ProgressUsecase{
		spaceRepo:       spaceRepo,
		enrollmentRepo:  enrollmentRepo,
		subjectRepo:     subjectRepo,
		topicRepo:       topicRepo,
		materialRepo:    materialRepo,
		progressRepo:    progressRepo,
		accountRepo:     accountRepo,
		quizAttemptRepo: quizAttemptRepo,
		quizOptionRepo:  quizOptionRepo,
		now:             func() time.Time { return clock().UTC() },
	}
}

var _ IProgressUsecase = (*ProgressUsecase)(nil)

// RecordMaterialProgress mencatat atau memperbarui status baca materi siswa (IN_PROGRESS / COMPLETED).
func (u *ProgressUsecase) RecordMaterialProgress(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
	materialID uuid.UUID,
	req request.UpdateMaterialProgressRequest,
) (*response.MaterialProgressResponse, error) {
	enrollment, err := requireOwnedEnrollment(ctx, u.enrollmentRepo, p, enrollmentID)
	if err != nil {
		return nil, err
	}
	if enrollment.Status != "ACTIVE" {
		return nil, apperr.Conflict("pendaftaran sudah tidak aktif")
	}

	material, err := u.materialRepo.FindByID(ctx, materialID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	if material.PublicationStatus != "PUBLISHED" {
		return nil, apperr.NotFound()
	}

	// Pastikan materi berada di ruang belajar yang sama dengan enrollment siswa
	spaceID, err := materialSpaceID(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, materialID)
	if err != nil {
		return nil, err
	}
	if spaceID != enrollment.LearningSpaceID {
		return nil, apperr.NotFound()
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status != "IN_PROGRESS" && status != "COMPLETED" {
		return nil, apperr.BadRequest("status progres tidak valid")
	}

	// Gunakan timestamp dari klien jika tidak melebihi waktu server saat ini (mendukung sinkronisasi offline)
	now := u.now()
	accessedAt := now
	if req.AccessedAt != nil {
		candidate := req.AccessedAt.UTC()
		if !candidate.After(now) {
			accessedAt = candidate
		}
	}

	existing, err := u.progressRepo.FindByEnrollmentAndMaterial(ctx, enrollment.ID, material.ID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Internal(err)
	}

	if existing != nil {
		// Status COMPLETED bersifat final (tidak boleh turun kembali ke IN_PROGRESS)
		if existing.Status == "COMPLETED" && status == "IN_PROGRESS" {
			return toMaterialProgressResponse(*existing), nil
		}

		firstOpened := now
		if existing.FirstOpenedAt != nil {
			firstOpened = *existing.FirstOpenedAt
		}
		if accessedAt.Before(firstOpened) {
			accessedAt = firstOpened
		}

		completedAt := existing.CompletedAt
		if status == "COMPLETED" && completedAt == nil {
			t := accessedAt
			completedAt = &t
		}

		progress := &entity.MaterialProgress{
			ID:             existing.ID,
			EnrollmentID:   existing.EnrollmentID,
			MaterialID:     existing.MaterialID,
			Status:         status,
			FirstOpenedAt:  &firstOpened,
			LastAccessedAt: &accessedAt,
			CompletedAt:    completedAt,
			CreatedAt:      existing.CreatedAt,
			UpdatedAt:      now,
		}

		if err := u.progressRepo.Upsert(ctx, progress); err != nil {
			return nil, apperr.Internal(err)
		}
		return toMaterialProgressResponse(*progress), nil
	}

	firstOpened := accessedAt
	var completedAt *time.Time
	if status == "COMPLETED" {
		t := accessedAt
		completedAt = &t
	}

	progress := &entity.MaterialProgress{
		ID:             uuid.New(),
		EnrollmentID:   enrollment.ID,
		MaterialID:     material.ID,
		Status:         status,
		FirstOpenedAt:  &firstOpened,
		LastAccessedAt: &accessedAt,
		CompletedAt:    completedAt,
		CreatedAt:      now,
		UpdatedAt:      now,
	}

	if err := u.progressRepo.Upsert(ctx, progress); err != nil {
		return nil, apperr.Internal(err)
	}
	return toMaterialProgressResponse(*progress), nil
}

// GetMaterialProgress mengambil status progres siswa untuk satu materi spesifik.
func (u *ProgressUsecase) GetMaterialProgress(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
	materialID uuid.UUID,
) (*response.MaterialProgressResponse, error) {
	enrollment, err := requireOwnedEnrollment(ctx, u.enrollmentRepo, p, enrollmentID)
	if err != nil {
		return nil, err
	}

	spaceID, err := materialSpaceID(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, materialID)
	if err != nil {
		return nil, err
	}
	if spaceID != enrollment.LearningSpaceID {
		return nil, apperr.NotFound()
	}

	progress, err := u.progressRepo.FindByEnrollmentAndMaterial(ctx, enrollment.ID, materialID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	return toMaterialProgressResponse(*progress), nil
}

// GetStudentProgress mengambil rekap progres materi dan daftar attempt kuis untuk siswa sendiri.
func (u *ProgressUsecase) GetStudentProgress(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
) (*response.StudentLearningProgressResponse, error) {
	enrollment, err := requireOwnedEnrollment(ctx, u.enrollmentRepo, p, enrollmentID)
	if err != nil {
		return nil, err
	}

	items, err := u.progressRepo.ListByEnrollmentID(ctx, enrollment.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	materials := make([]response.MaterialCompletionResponse, 0, len(items))
	for _, item := range items {
		materials = append(materials, toMaterialCompletionResponse(item))
	}

	rawAttempts, err := u.quizAttemptRepo.ListByEnrollmentID(ctx, enrollment.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	attempts := make([]response.QuizAttemptResultResponse, 0, len(rawAttempts))
	for _, a := range rawAttempts {
		attempts = append(attempts, *toQuizAttemptResultResponse(a))
	}

	return &response.StudentLearningProgressResponse{
		EnrollmentID:    enrollment.ID,
		LearningSpaceID: enrollment.LearningSpaceID,
		Materials:       materials,
		Attempts:        attempts,
	}, nil
}

// GetSpaceSummary menghitung statistik agregat satu ruang belajar untuk dashboard guru
// (jumlah siswa aktif, materi selesai, attempt kuis terkumpul, dan rata-rata skor).
func (u *ProgressUsecase) GetSpaceSummary(
	ctx context.Context,
	p *response.Principal,
	spaceID uuid.UUID,
) (*response.LearningSpaceProgressSummaryResponse, error) {
	if _, err := requireOwnedSpace(ctx, u.spaceRepo, p, spaceID); err != nil {
		return nil, err
	}

	enrollments, err := u.enrollmentRepo.ListByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	activeCount := 0
	for _, e := range enrollments {
		if e.Status == "ACTIVE" {
			activeCount++
		}
	}

	completedCount, err := u.progressRepo.CountCompletedByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	quizAttemptsCount, err := u.quizAttemptRepo.CountSubmittedByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	avgScore, err := u.quizAttemptRepo.AverageScoreByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	return &response.LearningSpaceProgressSummaryResponse{
		LearningSpaceID:     spaceID,
		StudentCount:        activeCount,
		MaterialCompletions: int(completedCount),
		QuizAttempts:        int(quizAttemptsCount),
		AverageScore:        avgScore,
	}, nil
}

// GetEnrollmentDetail menampilkan progres detail satu siswa beserta rincian jawaban kuisnya untuk guru.
func (u *ProgressUsecase) GetEnrollmentDetail(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
) (*response.TeacherLearningProgressResponse, error) {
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

	student, err := u.accountRepo.FindByID(ctx, enrollment.StudentAccountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	items, err := u.progressRepo.ListByEnrollmentID(ctx, enrollment.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	materials := make([]response.MaterialCompletionResponse, 0, len(items))
	for _, item := range items {
		materials = append(materials, toMaterialCompletionResponse(item))
	}

	rawAttempts, err := u.quizAttemptRepo.ListByEnrollmentID(ctx, enrollment.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	// Susun riwayat attempt beserta perbandingan pilihan siswa vs kunci jawaban benar
	attemptHistory := make([]response.QuizAttemptHistoryResponse, 0, len(rawAttempts))
	for _, a := range rawAttempts {
		answers, err := u.quizAttemptRepo.ListAnswersByAttemptID(ctx, a.ID)
		if err != nil {
			return nil, apperr.Internal(err)
		}

		qIDs := make([]uuid.UUID, 0, len(answers))
		for _, ans := range answers {
			qIDs = append(qIDs, ans.QuestionID)
		}

		opts, err := u.quizOptionRepo.ListByQuestionIDs(ctx, qIDs)
		if err != nil {
			return nil, apperr.Internal(err)
		}

		correctByQ := make(map[uuid.UUID]uuid.UUID, len(qIDs))
		for _, opt := range opts {
			if opt.IsCorrect {
				correctByQ[opt.QuestionID] = opt.ID
			}
		}

		qResults := make([]response.TeacherQuestionResultResponse, 0, len(answers))
		for _, ans := range answers {
			sel := ans.SelectedOptionID
			ic := ans.IsCorrect
			var corrPtr *uuid.UUID
			if cid, ok := correctByQ[ans.QuestionID]; ok {
				cCopy := cid
				corrPtr = &cCopy
			}
			qResults = append(qResults, response.TeacherQuestionResultResponse{
				QuestionID:       ans.QuestionID,
				SelectedOptionID: &sel,
				CorrectOptionID:  corrPtr,
				IsCorrect:        &ic,
				PointsAwarded:    ans.PointsAwarded,
			})
		}

		attemptHistory = append(attemptHistory, response.QuizAttemptHistoryResponse{
			Attempt:         *toQuizAttemptResultResponse(a),
			QuestionResults: qResults,
		})
	}

	return &response.TeacherLearningProgressResponse{
		Student:    toAccountResponse(*student),
		Enrollment: *toEnrollmentResponse(*enrollment),
		Materials:  materials,
		Attempts:   attemptHistory,
	}, nil
}

func toMaterialProgressResponse(m entity.MaterialProgress) *response.MaterialProgressResponse {
	return &response.MaterialProgressResponse{
		ID:             m.ID,
		EnrollmentID:   m.EnrollmentID,
		MaterialID:     m.MaterialID,
		Status:         m.Status,
		FirstOpenedAt:  m.FirstOpenedAt,
		LastAccessedAt: m.LastAccessedAt,
		CompletedAt:    m.CompletedAt,
		CreatedAt:      m.CreatedAt,
		UpdatedAt:      m.UpdatedAt,
	}
}

func toMaterialCompletionResponse(m entity.MaterialProgress) response.MaterialCompletionResponse {
	return response.MaterialCompletionResponse{
		MaterialID:     m.MaterialID,
		Status:         m.Status,
		FirstOpenedAt:  m.FirstOpenedAt,
		LastAccessedAt: m.LastAccessedAt,
		CompletedAt:    m.CompletedAt,
	}
}

func toAccountResponse(a entity.Account) response.AccountResponse {
	return response.AccountResponse{
		ID:          a.ID,
		Role:        a.Role,
		DisplayName: a.DisplayName,
		Email:       a.Email,
		Status:      a.Status,
		CreatedAt:   a.CreatedAt,
	}
}
