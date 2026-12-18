package usecase

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/request"
	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/repository"
)

// IQuizUsecase mendefinisikan kontrak bisnis untuk manajemen kuis (guru) serta pengerjaan dan penilaian percobaan kuis (siswa).
type IQuizUsecase interface {
	CreateQuiz(ctx context.Context, p *response.Principal, topicID uuid.UUID, req request.CreateQuizRequest) (*response.QuizResponse, error)
	ListTeacherQuizzes(ctx context.Context, p *response.Principal, topicID uuid.UUID) ([]response.QuizResponse, error)
	GetTeacherQuiz(ctx context.Context, p *response.Principal, quizID uuid.UUID) (*response.TeacherQuizDetailResponse, error)
	UpdateQuiz(ctx context.Context, p *response.Principal, quizID uuid.UUID, req request.UpdateQuizRequest) (*response.QuizResponse, error)

	CreateQuizVersion(ctx context.Context, p *response.Principal, quizID uuid.UUID, req request.CreateQuizVersionRequest) (*response.TeacherQuizVersionResponse, error)
	GetTeacherQuizVersion(ctx context.Context, p *response.Principal, versionID uuid.UUID) (*response.TeacherQuizVersionResponse, error)
	UpdateQuizVersion(ctx context.Context, p *response.Principal, versionID uuid.UUID, req request.UpdateQuizVersionRequest) (*response.TeacherQuizVersionResponse, error)
	PublishQuizVersion(ctx context.Context, p *response.Principal, versionID uuid.UUID) (*response.TeacherQuizVersionResponse, error)

	CreateQuestion(ctx context.Context, p *response.Principal, versionID uuid.UUID, req request.CreateQuizQuestionRequest) (*response.TeacherQuizQuestionResponse, error)
	UpdateQuestion(ctx context.Context, p *response.Principal, questionID uuid.UUID, req request.UpdateQuizQuestionRequest) (*response.TeacherQuizQuestionResponse, error)
	DeleteQuestion(ctx context.Context, p *response.Principal, questionID uuid.UUID) error

	CreateOption(ctx context.Context, p *response.Principal, questionID uuid.UUID, req request.CreateAnswerOptionRequest) (*response.TeacherQuizOptionResponse, error)
	UpdateOption(ctx context.Context, p *response.Principal, optionID uuid.UUID, req request.UpdateAnswerOptionRequest) (*response.TeacherQuizOptionResponse, error)
	DeleteOption(ctx context.Context, p *response.Principal, optionID uuid.UUID) error

	ListStudentQuizzes(ctx context.Context, p *response.Principal, topicID uuid.UUID) ([]response.StudentQuizSummaryResponse, error)
	GetStudentQuizVersion(ctx context.Context, p *response.Principal, quizID uuid.UUID) (*response.StudentQuizVersionResponse, error)
	StartQuizAttempt(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID, req request.StartQuizAttemptRequest) (*response.QuizAttemptResultResponse, error)
	SubmitQuizAttempt(ctx context.Context, p *response.Principal, enrollmentID, attemptID uuid.UUID, req request.SubmitQuizAttemptRequest) (*response.QuizAttemptResultResponse, error)
	ListStudentQuizAttempts(ctx context.Context, p *response.Principal, enrollmentID uuid.UUID) ([]response.QuizAttemptResultResponse, error)
	GetStudentQuizAttempt(ctx context.Context, p *response.Principal, enrollmentID, attemptID uuid.UUID) (*response.QuizAttemptResultResponse, error)
}

// QuizUsecase mengimplementasikan logika domain kuis, versioning, soal, opsi jawaban, dan attempt.
type QuizUsecase struct {
	txManager      repository.TxManager
	spaceRepo      repository.ILearningSpaceRepository
	enrollmentRepo repository.IEnrollmentRepository
	subjectRepo    repository.ISubjectRepository
	topicRepo      repository.ITopicRepository
	quizRepo       repository.IQuizRepository
	versionRepo    repository.IQuizVersionRepository
	questionRepo   repository.IQuizQuestionRepository
	optionRepo     repository.IQuizOptionRepository
	attemptRepo    repository.IQuizAttemptRepository
	now            func() time.Time
}

// NewQuizUsecase menginisialisasi instance QuizUsecase dengan seluruh dependensi repository.
func NewQuizUsecase(
	txManager repository.TxManager,
	spaceRepo repository.ILearningSpaceRepository,
	enrollmentRepo repository.IEnrollmentRepository,
	subjectRepo repository.ISubjectRepository,
	topicRepo repository.ITopicRepository,
	quizRepo repository.IQuizRepository,
	versionRepo repository.IQuizVersionRepository,
	questionRepo repository.IQuizQuestionRepository,
	optionRepo repository.IQuizOptionRepository,
	attemptRepo repository.IQuizAttemptRepository,
	now ...func() time.Time,
) IQuizUsecase {
	clock := time.Now
	if len(now) > 0 && now[0] != nil {
		clock = now[0]
	}
	return &QuizUsecase{
		txManager:      txManager,
		spaceRepo:      spaceRepo,
		enrollmentRepo: enrollmentRepo,
		subjectRepo:    subjectRepo,
		topicRepo:      topicRepo,
		quizRepo:       quizRepo,
		versionRepo:    versionRepo,
		questionRepo:   questionRepo,
		optionRepo:     optionRepo,
		attemptRepo:    attemptRepo,
		now:            func() time.Time { return clock().UTC() },
	}
}

var _ IQuizUsecase = (*QuizUsecase)(nil)

// TEACHER — QUIZ CRUD
// CreateQuiz membuat wadah kuis baru di dalam topik yang dimiliki guru.
func (u *QuizUsecase) CreateQuiz(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
	req request.CreateQuizRequest,
) (*response.QuizResponse, error) {
	// Pastikan topik valid dan dimiliki oleh guru yang login
	topic, err := requireOwnedTopic(ctx, u.topicRepo, u.subjectRepo, u.spaceRepo, p, topicID)
	if err != nil {
		return nil, err
	}
	if topic.Status != "ACTIVE" {
		return nil, apperr.BadRequest("topik sudah diarsipkan")
	}

	// Tolak pembuatan kuis jika mata pelajaran atau ruang belajar induk sudah diarsipkan
	subject, err := u.subjectRepo.FindByID(ctx, topic.SubjectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if subject.Status != "ACTIVE" {
		return nil, apperr.BadRequest("mata pelajaran sudah diarsipkan")
	}

	space, err := u.spaceRepo.FindByID(ctx, subject.LearningSpaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if space.Status != "ACTIVE" {
		return nil, apperr.BadRequest("ruang belajar sudah diarsipkan")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, apperr.BadRequest("judul kuis tidak boleh kosong")
	}

	now := u.now()
	quiz := &entity.Quiz{
		ID:          uuid.New(),
		TopicID:     topic.ID,
		Title:       title,
		Description: normalizeOptionalString(req.Description),
		Status:      "ACTIVE",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := u.quizRepo.Create(ctx, quiz); err != nil {
		return nil, apperr.Internal(err)
	}

	return toQuizResponse(*quiz), nil
}

// ListTeacherQuizzes mengambil seluruh daftar kuis (ACTIVE maupun ARCHIVED) dalam satu topik milik guru.
func (u *QuizUsecase) ListTeacherQuizzes(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
) ([]response.QuizResponse, error) {
	if _, err := requireOwnedTopic(ctx, u.topicRepo, u.subjectRepo, u.spaceRepo, p, topicID); err != nil {
		return nil, err
	}

	quizzes, err := u.quizRepo.ListByTopicID(ctx, topicID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.QuizResponse, 0, len(quizzes))
	for _, q := range quizzes {
		res = append(res, *toQuizResponse(q))
	}
	return res, nil
}

// GetTeacherQuiz mengambil detail kuis beserta ringkasan semua versi yang pernah dibuat.
func (u *QuizUsecase) GetTeacherQuiz(
	ctx context.Context,
	p *response.Principal,
	quizID uuid.UUID,
) (*response.TeacherQuizDetailResponse, error) {
	quiz, err := u.requireOwnedQuiz(ctx, p, quizID)
	if err != nil {
		return nil, err
	}

	versions, err := u.versionRepo.ListByQuizID(ctx, quiz.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	summaries := make([]response.QuizVersionSummaryResponse, 0, len(versions))
	for _, v := range versions {
		summaries = append(summaries, response.QuizVersionSummaryResponse{
			ID:            v.ID,
			QuizID:        v.QuizID,
			VersionNumber: v.VersionNumber,
			Status:        v.Status,
			CreatedAt:     v.CreatedAt,
			PublishedAt:   v.PublishedAt,
		})
	}

	return &response.TeacherQuizDetailResponse{
		QuizResponse: *toQuizResponse(*quiz),
		Versions:     summaries,
	}, nil
}

// UpdateQuiz memperbarui metadata kuis (judul, deskripsi, atau status arsip).
func (u *QuizUsecase) UpdateQuiz(
	ctx context.Context,
	p *response.Principal,
	quizID uuid.UUID,
	req request.UpdateQuizRequest,
) (*response.QuizResponse, error) {
	quiz, err := u.requireOwnedQuiz(ctx, p, quizID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, apperr.BadRequest("judul kuis tidak boleh kosong")
		}
		quiz.Title = title
	}
	if req.Description != nil {
		quiz.Description = normalizeOptionalString(req.Description)
	}
	if req.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*req.Status))
		if status != "ACTIVE" && status != "ARCHIVED" {
			return nil, apperr.BadRequest("status hanya bisa ACTIVE atau ARCHIVED")
		}
		quiz.Status = status
	}

	quiz.UpdatedAt = u.now()
	if err := u.quizRepo.Update(ctx, quiz); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	return toQuizResponse(*quiz), nil
}

// TEACHER — QUIZ VERSIONING & PUBLISH
// CreateQuizVersion membuat draf versi baru kuis. Hanya satu versi DRAFT yang diizinkan per kuis.
func (u *QuizUsecase) CreateQuizVersion(
	ctx context.Context,
	p *response.Principal,
	quizID uuid.UUID,
	req request.CreateQuizVersionRequest,
) (*response.TeacherQuizVersionResponse, error) {
	quiz, err := u.requireOwnedQuiz(ctx, p, quizID)
	if err != nil {
		return nil, err
	}
	if quiz.Status != "ACTIVE" {
		return nil, apperr.BadRequest("kuis sudah diarsipkan")
	}

	// Cek apakah masih ada draf aktif sebelum membuka transaksi
	existingDraft, err := u.versionRepo.FindDraftByQuizID(ctx, quiz.ID)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Internal(err)
	}
	if existingDraft != nil {
		return nil, apperr.Conflict("masih ada versi draf yang belum dipublikasikan")
	}

	settingsJSON, err := normalizeJSONObject(req.SettingsJSON, "settings_json", true)
	if err != nil {
		return nil, err
	}

	var created *entity.QuizVersion
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		nextNum, err := r.QuizVersions.NextVersionNumber(ctx, quiz.ID)
		if err != nil {
			return err
		}

		v := &entity.QuizVersion{
			ID:            uuid.New(),
			QuizID:        quiz.ID,
			VersionNumber: nextNum,
			Instructions:  normalizeOptionalString(req.Instructions),
			SettingsJSON:  settingsJSON,
			Status:        "DRAFT",
			CreatedAt:     u.now(),
		}

		// Unique partial index (quiz_id WHERE status = 'DRAFT') mencegah draf ganda secara konkuren
		if err := r.QuizVersions.Create(ctx, v); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return apperr.Conflict("masih ada versi draf yang belum dipublikasikan")
			}
			return err
		}

		created = v
		return nil
	})
	if err != nil {
		if appErr, ok := apperr.As(err); ok {
			return nil, appErr
		}
		return nil, apperr.Internal(err)
	}

	return toTeacherQuizVersionResponse(*created, []response.TeacherQuizQuestionResponse{}), nil
}

// GetTeacherQuizVersion mengambil isi lengkap satu versi kuis beserta seluruh soal dan kunci jawabannya.
func (u *QuizUsecase) GetTeacherQuizVersion(
	ctx context.Context,
	p *response.Principal,
	versionID uuid.UUID,
) (*response.TeacherQuizVersionResponse, error) {
	version, _, err := u.requireOwnedQuizVersion(ctx, p, versionID)
	if err != nil {
		return nil, err
	}

	questions, err := u.buildTeacherQuestions(ctx, version.ID)
	if err != nil {
		return nil, err
	}

	return toTeacherQuizVersionResponse(*version, questions), nil
}

// UpdateQuizVersion mengubah instruksi atau pengaturan versi kuis yang masih berstatus DRAFT.
func (u *QuizUsecase) UpdateQuizVersion(
	ctx context.Context,
	p *response.Principal,
	versionID uuid.UUID,
	req request.UpdateQuizVersionRequest,
) (*response.TeacherQuizVersionResponse, error) {
	version, _, err := u.requireOwnedQuizVersion(ctx, p, versionID)
	if err != nil {
		return nil, err
	}
	// Versi PUBLISHED bersifat immutable agar riwayat nilai siswa tidak berubah
	if version.Status != "DRAFT" {
		return nil, apperr.Conflict("hanya versi berstatus DRAFT yang dapat diubah")
	}

	if req.Instructions != nil {
		version.Instructions = normalizeOptionalString(req.Instructions)
	}
	if len(req.SettingsJSON) > 0 {
		settingsJSON, err := normalizeJSONObject(req.SettingsJSON, "settings_json", false)
		if err != nil {
			return nil, err
		}
		version.SettingsJSON = settingsJSON
	}

	if err := u.versionRepo.Update(ctx, version); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, apperr.Conflict("hanya versi berstatus DRAFT yang dapat diubah")
		}
		return nil, apperr.Internal(err)
	}

	questions, err := u.buildTeacherQuestions(ctx, version.ID)
	if err != nil {
		return nil, err
	}

	return toTeacherQuizVersionResponse(*version, questions), nil
}

// PublishQuizVersion memvalidasi kelengkapan soal & kunci jawaban lalu memublikasikan versi DRAFT.
func (u *QuizUsecase) PublishQuizVersion(
	ctx context.Context,
	p *response.Principal,
	versionID uuid.UUID,
) (*response.TeacherQuizVersionResponse, error) {
	version, quiz, err := u.requireOwnedQuizVersion(ctx, p, versionID)
	if err != nil {
		return nil, err
	}
	if quiz.Status != "ACTIVE" {
		return nil, apperr.BadRequest("kuis sudah diarsipkan")
	}
	if version.Status != "DRAFT" {
		return nil, apperr.Conflict("hanya versi berstatus DRAFT yang dapat dipublikasikan")
	}

	// Validasi minimal 1 soal dalam versi ini
	questions, err := u.questionRepo.ListByVersionID(ctx, version.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if len(questions) == 0 {
		return nil, apperr.BadRequest("versi kuis harus memiliki minimal 1 pertanyaan")
	}

	questionIDs := make([]uuid.UUID, 0, len(questions))
	for _, q := range questions {
		questionIDs = append(questionIDs, q.ID)
	}

	options, err := u.optionRepo.ListByQuestionIDs(ctx, questionIDs)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	optsByQ := make(map[uuid.UUID][]entity.QuizOption, len(questions))
	for _, opt := range options {
		optsByQ[opt.QuestionID] = append(optsByQ[opt.QuestionID], opt)
	}

	// Setiap pertanyaan wajib punya >= 2 opsi dan tepat 1 jawaban benar
	for _, q := range questions {
		qOpts := optsByQ[q.ID]
		if len(qOpts) < 2 {
			return nil, apperr.BadRequest("setiap pertanyaan harus memiliki minimal 2 pilihan jawaban")
		}
		correctCount := 0
		for _, opt := range qOpts {
			if opt.IsCorrect {
				correctCount++
			}
		}
		if correctCount != 1 {
			return nil, apperr.BadRequest("setiap pertanyaan pilihan ganda harus memiliki tepat 1 jawaban benar")
		}
	}

	now := u.now()
	if err := u.versionRepo.Publish(ctx, version.ID, now); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, apperr.Conflict("hanya versi berstatus DRAFT yang dapat dipublikasikan")
		}
		return nil, apperr.Internal(err)
	}

	version.Status = "PUBLISHED"
	version.PublishedAt = &now

	teacherQuestions := mapTeacherQuestions(questions, optsByQ)
	return toTeacherQuizVersionResponse(*version, teacherQuestions), nil
}

// TEACHER — QUESTIONS & ANSWER OPTIONS (HANYA PADA VERSI DRAFT)
// CreateQuestion menambahkan pertanyaan baru (beserta opsi awal jika disertakan) ke versi DRAFT.
func (u *QuizUsecase) CreateQuestion(
	ctx context.Context,
	p *response.Principal,
	versionID uuid.UUID,
	req request.CreateQuizQuestionRequest,
) (*response.TeacherQuizQuestionResponse, error) {
	version, _, err := u.requireOwnedQuizVersion(ctx, p, versionID)
	if err != nil {
		return nil, err
	}
	if version.Status != "DRAFT" {
		return nil, apperr.Conflict("versi kuis yang sudah dipublikasikan tidak dapat diubah")
	}

	promptJSON, err := normalizeJSONObject(req.PromptJSON, "prompt_json", false)
	if err != nil {
		return nil, err
	}

	qType := "MULTIPLE_CHOICE"
	if strings.TrimSpace(req.QuestionType) != "" {
		qType = strings.ToUpper(strings.TrimSpace(req.QuestionType))
	}
	if qType != "MULTIPLE_CHOICE" {
		return nil, apperr.BadRequest("question_type hanya mendukung MULTIPLE_CHOICE")
	}

	// Default bobot nilai 1.000 jika tidak diisi
	points := "1.000"
	if req.Points != nil {
		milli, err := parseMilliPoints(*req.Points)
		if err != nil {
			return nil, apperr.BadRequest("nilai points tidak valid")
		}
		points = formatMilliPoints(milli)
	}

	if req.Position < 0 {
		return nil, apperr.BadRequest("urutan tidak boleh negatif")
	}

	now := u.now()
	question := &entity.QuizQuestion{
		ID:            uuid.New(),
		QuizVersionID: version.ID,
		PromptJSON:    promptJSON,
		QuestionType:  qType,
		Points:        points,
		Position:      req.Position,
		CreatedAt:     now,
	}

	optEntities := make([]entity.QuizOption, 0, len(req.Options))
	for _, optReq := range req.Options {
		contentJSON, err := normalizeJSONObject(optReq.ContentJSON, "content_json", false)
		if err != nil {
			return nil, err
		}
		if optReq.Position < 0 {
			return nil, apperr.BadRequest("urutan pilihan tidak boleh negatif")
		}
		optEntities = append(optEntities, entity.QuizOption{
			ID:          uuid.New(),
			QuestionID:  question.ID,
			ContentJSON: contentJSON,
			IsCorrect:   optReq.IsCorrect,
			Position:    optReq.Position,
			CreatedAt:   now,
		})
	}

	// Simpan pertanyaan dan seluruh opsi bawaannya dalam satu transaksi atomik
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		if err := r.QuizQuestions.Create(ctx, question); err != nil {
			return err
		}
		for i := range optEntities {
			if err := r.QuizOptions.Create(ctx, &optEntities[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}

	optResponses := make([]response.TeacherQuizOptionResponse, 0, len(optEntities))
	for _, opt := range optEntities {
		optResponses = append(optResponses, toTeacherQuizOptionResponse(opt))
	}

	return &response.TeacherQuizQuestionResponse{
		ID:           question.ID,
		PromptJSON:   question.PromptJSON,
		QuestionType: question.QuestionType,
		Points:       question.Points,
		Position:     question.Position,
		Options:      optResponses,
	}, nil
}

// UpdateQuestion memperbarui isi pertanyaan pada versi kuis yang masih berstatus DRAFT.
func (u *QuizUsecase) UpdateQuestion(
	ctx context.Context,
	p *response.Principal,
	questionID uuid.UUID,
	req request.UpdateQuizQuestionRequest,
) (*response.TeacherQuizQuestionResponse, error) {
	question, version, err := u.requireOwnedQuestion(ctx, p, questionID)
	if err != nil {
		return nil, err
	}
	if version.Status != "DRAFT" {
		return nil, apperr.Conflict("versi kuis yang sudah dipublikasikan tidak dapat diubah")
	}

	if len(req.PromptJSON) > 0 {
		promptJSON, err := normalizeJSONObject(req.PromptJSON, "prompt_json", false)
		if err != nil {
			return nil, err
		}
		question.PromptJSON = promptJSON
	}
	if req.QuestionType != nil {
		qType := strings.ToUpper(strings.TrimSpace(*req.QuestionType))
		if qType != "MULTIPLE_CHOICE" {
			return nil, apperr.BadRequest("question_type hanya mendukung MULTIPLE_CHOICE")
		}
		question.QuestionType = qType
	}
	if req.Points != nil {
		milli, err := parseMilliPoints(*req.Points)
		if err != nil {
			return nil, apperr.BadRequest("nilai points tidak valid")
		}
		question.Points = formatMilliPoints(milli)
	}
	if req.Position != nil {
		if *req.Position < 0 {
			return nil, apperr.BadRequest("urutan tidak boleh negatif")
		}
		question.Position = *req.Position
	}

	if err := u.questionRepo.Update(ctx, question); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	options, err := u.optionRepo.ListByQuestionID(ctx, question.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	optResponses := make([]response.TeacherQuizOptionResponse, 0, len(options))
	for _, opt := range options {
		optResponses = append(optResponses, toTeacherQuizOptionResponse(opt))
	}

	return &response.TeacherQuizQuestionResponse{
		ID:           question.ID,
		PromptJSON:   question.PromptJSON,
		QuestionType: question.QuestionType,
		Points:       question.Points,
		Position:     question.Position,
		Options:      optResponses,
	}, nil
}

// DeleteQuestion menghapus pertanyaan beserta seluruh pilihan jawabannya pada versi DRAFT.
func (u *QuizUsecase) DeleteQuestion(
	ctx context.Context,
	p *response.Principal,
	questionID uuid.UUID,
) error {
	question, version, err := u.requireOwnedQuestion(ctx, p, questionID)
	if err != nil {
		return err
	}
	if version.Status != "DRAFT" {
		return apperr.Conflict("versi kuis yang sudah dipublikasikan tidak dapat diubah")
	}

	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		if err := r.QuizOptions.DeleteByQuestionID(ctx, question.ID); err != nil {
			return err
		}
		return r.QuizQuestions.Delete(ctx, question.ID)
	})
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.NotFound()
		}
		return apperr.Internal(err)
	}
	return nil
}

// CreateOption menambahkan pilihan jawaban baru ke sebuah pertanyaan pada versi DRAFT.
func (u *QuizUsecase) CreateOption(
	ctx context.Context,
	p *response.Principal,
	questionID uuid.UUID,
	req request.CreateAnswerOptionRequest,
) (*response.TeacherQuizOptionResponse, error) {
	question, version, err := u.requireOwnedQuestion(ctx, p, questionID)
	if err != nil {
		return nil, err
	}
	if version.Status != "DRAFT" {
		return nil, apperr.Conflict("versi kuis yang sudah dipublikasikan tidak dapat diubah")
	}

	contentJSON, err := normalizeJSONObject(req.ContentJSON, "content_json", false)
	if err != nil {
		return nil, err
	}
	if req.Position < 0 {
		return nil, apperr.BadRequest("urutan pilihan tidak boleh negatif")
	}

	option := &entity.QuizOption{
		ID:          uuid.New(),
		QuestionID:  question.ID,
		ContentJSON: contentJSON,
		IsCorrect:   req.IsCorrect,
		Position:    req.Position,
		CreatedAt:   u.now(),
	}

	if err := u.optionRepo.Create(ctx, option); err != nil {
		return nil, apperr.Internal(err)
	}

	res := toTeacherQuizOptionResponse(*option)
	return &res, nil
}

// UpdateOption mengubah teks, status kunci jawaban, atau posisi opsi pada versi DRAFT.
func (u *QuizUsecase) UpdateOption(
	ctx context.Context,
	p *response.Principal,
	optionID uuid.UUID,
	req request.UpdateAnswerOptionRequest,
) (*response.TeacherQuizOptionResponse, error) {
	option, version, err := u.requireOwnedOption(ctx, p, optionID)
	if err != nil {
		return nil, err
	}
	if version.Status != "DRAFT" {
		return nil, apperr.Conflict("versi kuis yang sudah dipublikasikan tidak dapat diubah")
	}

	if len(req.ContentJSON) > 0 {
		contentJSON, err := normalizeJSONObject(req.ContentJSON, "content_json", false)
		if err != nil {
			return nil, err
		}
		option.ContentJSON = contentJSON
	}
	if req.IsCorrect != nil {
		option.IsCorrect = *req.IsCorrect
	}
	if req.Position != nil {
		if *req.Position < 0 {
			return nil, apperr.BadRequest("urutan pilihan tidak boleh negatif")
		}
		option.Position = *req.Position
	}

	if err := u.optionRepo.Update(ctx, option); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	res := toTeacherQuizOptionResponse(*option)
	return &res, nil
}

// DeleteOption menghapus satu pilihan jawaban pada versi DRAFT.
func (u *QuizUsecase) DeleteOption(
	ctx context.Context,
	p *response.Principal,
	optionID uuid.UUID,
) error {
	option, version, err := u.requireOwnedOption(ctx, p, optionID)
	if err != nil {
		return err
	}
	if version.Status != "DRAFT" {
		return apperr.Conflict("versi kuis yang sudah dipublikasikan tidak dapat diubah")
	}

	if err := u.optionRepo.Delete(ctx, option.ID); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return apperr.NotFound()
		}
		return apperr.Internal(err)
	}
	return nil
}

// STUDENT — DISCOVERY, ATTEMPT LIFECYCLE & AUTO-GRADING
// ListStudentQuizzes menampilkan kuis aktif yang sudah memiliki versi PUBLISHED pada suatu topik.
func (u *QuizUsecase) ListStudentQuizzes(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
) ([]response.StudentQuizSummaryResponse, error) {
	topic, err := u.topicRepo.FindByID(ctx, topicID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	subject, err := u.subjectRepo.FindByID(ctx, topic.SubjectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	// Pastikan siswa terdaftar aktif pada ruang belajar pemilik topik ini
	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, subject.LearningSpaceID); err != nil {
		return nil, err
	}

	space, err := u.spaceRepo.FindByID(ctx, subject.LearningSpaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if space.Status != "ACTIVE" || subject.Status != "ACTIVE" || topic.Status != "ACTIVE" {
		return nil, apperr.NotFound()
	}

	quizzes, err := u.quizRepo.ListPublishedByTopicID(ctx, topic.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.StudentQuizSummaryResponse, 0, len(quizzes))
	for _, q := range quizzes {
		v, err := u.versionRepo.FindLatestPublishedByQuizID(ctx, q.ID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				continue
			}
			return nil, apperr.Internal(err)
		}
		res = append(res, response.StudentQuizSummaryResponse{
			ID:                 q.ID,
			TopicID:            q.TopicID,
			Title:              q.Title,
			Description:        q.Description,
			PublishedVersionID: v.ID,
			VersionNumber:      v.VersionNumber,
		})
	}

	return res, nil
}

// GetStudentQuizVersion mengambil soal versi PUBLISHED terbaru tanpa membocorkan field is_correct.
func (u *QuizUsecase) GetStudentQuizVersion(
	ctx context.Context,
	p *response.Principal,
	quizID uuid.UUID,
) (*response.StudentQuizVersionResponse, error) {
	quiz, err := u.quizRepo.FindByID(ctx, quizID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	spaceID, activeHierarchy, err := u.topicHierarchyState(ctx, quiz.TopicID)
	if err != nil {
		return nil, err
	}

	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, spaceID); err != nil {
		return nil, err
	}
	if !activeHierarchy || quiz.Status != "ACTIVE" {
		return nil, apperr.NotFound()
	}

	version, err := u.versionRepo.FindLatestPublishedByQuizID(ctx, quiz.ID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	questions, err := u.questionRepo.ListByVersionID(ctx, version.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	questionIDs := make([]uuid.UUID, 0, len(questions))
	for _, q := range questions {
		questionIDs = append(questionIDs, q.ID)
	}

	options, err := u.optionRepo.ListByQuestionIDs(ctx, questionIDs)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	// Petakan ke StudentQuizOptionResponse yang tidak memuat kunci jawaban (IsCorrect)
	optsByQ := make(map[uuid.UUID][]response.StudentQuizOptionResponse, len(questions))
	for _, opt := range options {
		optsByQ[opt.QuestionID] = append(optsByQ[opt.QuestionID], response.StudentQuizOptionResponse{
			ID:          opt.ID,
			ContentJSON: opt.ContentJSON,
			Position:    opt.Position,
		})
	}

	studentQuestions := make([]response.StudentQuizQuestionResponse, 0, len(questions))
	for _, q := range questions {
		qOpts := optsByQ[q.ID]
		if qOpts == nil {
			qOpts = make([]response.StudentQuizOptionResponse, 0)
		}
		studentQuestions = append(studentQuestions, response.StudentQuizQuestionResponse{
			ID:           q.ID,
			PromptJSON:   q.PromptJSON,
			QuestionType: q.QuestionType,
			Points:       q.Points,
			Position:     q.Position,
			Options:      qOpts,
		})
	}

	return &response.StudentQuizVersionResponse{
		ID:            version.ID,
		QuizID:        version.QuizID,
		VersionNumber: version.VersionNumber,
		Instructions:  version.Instructions,
		SettingsJSON:  version.SettingsJSON,
		Questions:     studentQuestions,
	}, nil
}

// StartQuizAttempt memulai percobaan kuis baru secara idempoten berdasarkan client_attempt_id.
func (u *QuizUsecase) StartQuizAttempt(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
	req request.StartQuizAttemptRequest,
) (*response.QuizAttemptResultResponse, error) {
	if p == nil || p.Role != entity.RoleStudent {
		return nil, apperr.Forbidden()
	}

	versionID, err := uuid.Parse(strings.TrimSpace(req.QuizVersionID))
	if err != nil {
		return nil, apperr.BadRequest("quiz_version_id tidak valid")
	}

	clientAttemptID := strings.TrimSpace(req.ClientAttemptID)
	if clientAttemptID == "" {
		return nil, apperr.BadRequest("client_attempt_id tidak boleh kosong")
	}

	var result *entity.QuizAttempt
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		// Kunci baris enrollment (FOR UPDATE) agar perhitungan attempt_number & max_attempts bebas race condition
		enrollment, err := r.Enrollments.FindByIDForUpdate(ctx, enrollmentID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}
		if enrollment.StudentAccountID != p.UserID {
			return apperr.NotFound()
		}
		if enrollment.Status != "ACTIVE" {
			return apperr.Conflict("pendaftaran sudah tidak aktif")
		}

		// Idempotency check: jika client_attempt_id sama sudah pernah dibuat oleh enrollment & versi ini, kembalikan saja
		existingByClient, err := r.QuizAttempts.FindByClientAttemptID(ctx, clientAttemptID)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		if existingByClient != nil {
			if existingByClient.EnrollmentID != enrollment.ID || existingByClient.QuizVersionID != versionID {
				return apperr.Conflict("client_attempt_id sudah digunakan")
			}
			result = existingByClient
			return nil
		}

		// Validasi hierarki ruang belajar -> mapel -> topik -> kuis -> versi PUBLISHED
		version, err := r.QuizVersions.FindByID(ctx, versionID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}
		if version.Status != "PUBLISHED" {
			return apperr.NotFound()
		}

		quiz, err := r.Quizzes.FindByID(ctx, version.QuizID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}

		topic, err := r.Topics.FindByID(ctx, quiz.TopicID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}

		subject, err := r.Subjects.FindByID(ctx, topic.SubjectID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}

		space, err := r.LearningSpaces.FindByID(ctx, subject.LearningSpaceID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}

		if space.ID != enrollment.LearningSpaceID {
			return apperr.NotFound()
		}
		if space.Status != "ACTIVE" || subject.Status != "ACTIVE" || topic.Status != "ACTIVE" || quiz.Status != "ACTIVE" {
			return apperr.NotFound()
		}

		// Cek batas maksimum percobaan jika dikonfigurasi di settings_json ("max_attempts")
		maxAttempts := parseMaxAttempts(version.SettingsJSON)
		if maxAttempts != nil && *maxAttempts > 0 {
			attempts, err := r.QuizAttempts.ListByEnrollmentAndVersion(ctx, enrollment.ID, version.ID)
			if err != nil {
				return err
			}
			if len(attempts) >= *maxAttempts {
				return apperr.Conflict("batas maksimum percobaan kuis telah tercapai")
			}
		}

		nextNum, err := r.QuizAttempts.NextAttemptNumber(ctx, enrollment.ID, version.ID)
		if err != nil {
			return err
		}

		now := u.now()
		attempt := &entity.QuizAttempt{
			ID:              uuid.New(),
			EnrollmentID:    enrollment.ID,
			QuizVersionID:   version.ID,
			AttemptNumber:   nextNum,
			ClientAttemptID: clientAttemptID,
			Status:          "IN_PROGRESS",
			StartedAt:       now,
			CreatedAt:       now,
			UpdatedAt:       now,
		}

		if err := r.QuizAttempts.Create(ctx, attempt); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return apperr.Conflict("percobaan kuis konflik atau duplikat")
			}
			return err
		}

		result = attempt
		return nil
	})
	if err != nil {
		if appErr, ok := apperr.As(err); ok {
			return nil, appErr
		}
		return nil, apperr.Internal(err)
	}

	return toQuizAttemptResultResponse(*result), nil
}

// SubmitQuizAttempt menyimpan jawaban siswa, menghitung skor secara presisi (milli-points), dan menutup attempt.
func (u *QuizUsecase) SubmitQuizAttempt(
	ctx context.Context,
	p *response.Principal,
	enrollmentID, attemptID uuid.UUID,
	req request.SubmitQuizAttemptRequest,
) (*response.QuizAttemptResultResponse, error) {
	enrollment, err := requireOwnedEnrollment(ctx, u.enrollmentRepo, p, enrollmentID)
	if err != nil {
		return nil, err
	}
	if enrollment.Status != "ACTIVE" {
		return nil, apperr.Conflict("pendaftaran sudah tidak aktif")
	}

	var submitted *entity.QuizAttempt
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		// Kunci baris attempt agar tidak bisa disubmit dua kali secara bersamaan
		attempt, err := r.QuizAttempts.FindByIDForUpdate(ctx, attemptID)
		if err != nil {
			if errors.Is(err, repository.ErrNotFound) {
				return apperr.NotFound()
			}
			return err
		}
		if attempt.EnrollmentID != enrollment.ID {
			return apperr.NotFound()
		}
		if attempt.Status != "IN_PROGRESS" {
			return apperr.Conflict("percobaan kuis sudah dikumpulkan atau tidak aktif")
		}

		// Ambil seluruh pertanyaan pada versi kuis ini untuk menghitung max_score dan validasi jawaban
		questions, err := r.QuizQuestions.ListByVersionID(ctx, attempt.QuizVersionID)
		if err != nil {
			return err
		}

		questionMap := make(map[uuid.UUID]entity.QuizQuestion, len(questions))
		questionIDs := make([]uuid.UUID, 0, len(questions))
		var maxScoreMilli int64
		for _, q := range questions {
			questionMap[q.ID] = q
			questionIDs = append(questionIDs, q.ID)
			pts, err := parseMilliPoints(q.Points)
			if err != nil {
				return err
			}
			maxScoreMilli += pts
		}

		options, err := r.QuizOptions.ListByQuestionIDs(ctx, questionIDs)
		if err != nil {
			return err
		}

		optionMap := make(map[uuid.UUID]entity.QuizOption, len(options))
		for _, opt := range options {
			optionMap[opt.ID] = opt
		}

		now := u.now()
		seenQuestions := make(map[uuid.UUID]struct{}, len(req.Answers))
		answerEntities := make([]entity.QuizAttemptAnswer, 0, len(req.Answers))
		var scoreMilli int64

		// Auto-grading setiap jawaban yang dikirim siswa
		for _, ans := range req.Answers {
			qID, err := uuid.Parse(strings.TrimSpace(ans.QuestionID))
			if err != nil {
				return apperr.BadRequest("question_id tidak valid")
			}
			optID, err := uuid.Parse(strings.TrimSpace(ans.SelectedOptionID))
			if err != nil {
				return apperr.BadRequest("selected_option_id tidak valid")
			}

			if _, dup := seenQuestions[qID]; dup {
				return apperr.BadRequest("terdapat jawaban duplikat untuk pertanyaan yang sama")
			}
			seenQuestions[qID] = struct{}{}

			q, exists := questionMap[qID]
			if !exists {
				return apperr.BadRequest("pertanyaan tidak ditemukan pada versi kuis ini")
			}

			opt, optExists := optionMap[optID]
			if !optExists || opt.QuestionID != q.ID {
				return apperr.BadRequest("pilihan jawaban tidak sesuai dengan pertanyaan")
			}

			var awardedMilli int64
			if opt.IsCorrect {
				pts, err := parseMilliPoints(q.Points)
				if err != nil {
					return err
				}
				awardedMilli = pts
				scoreMilli += pts
			}

			answerEntities = append(answerEntities, entity.QuizAttemptAnswer{
				ID:               uuid.New(),
				AttemptID:        attempt.ID,
				QuestionID:       q.ID,
				SelectedOptionID: opt.ID,
				IsCorrect:        opt.IsCorrect,
				PointsAwarded:    formatMilliPoints(awardedMilli),
				AnsweredAt:       now,
				CreatedAt:        now,
			})
		}

		if err := r.QuizAttempts.CreateAnswers(ctx, answerEntities); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return apperr.Conflict("jawaban untuk percobaan ini sudah tercatat")
			}
			return err
		}

		scoreStr := formatMilliPoints(scoreMilli)
		maxScoreStr := formatMilliPoints(maxScoreMilli)
		attempt.Status = "SUBMITTED"
		attempt.Score = &scoreStr
		attempt.MaxScore = &maxScoreStr
		attempt.SubmittedAt = &now
		attempt.UpdatedAt = now

		if err := r.QuizAttempts.Submit(ctx, attempt); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				return apperr.Conflict("percobaan kuis sudah dikumpulkan")
			}
			return err
		}

		submitted = attempt
		return nil
	})
	if err != nil {
		if appErr, ok := apperr.As(err); ok {
			return nil, appErr
		}
		return nil, apperr.Internal(err)
	}

	return toQuizAttemptResultResponse(*submitted), nil
}

// ListStudentQuizAttempts mengambil riwayat seluruh percobaan kuis siswa pada sebuah enrollment.
func (u *QuizUsecase) ListStudentQuizAttempts(
	ctx context.Context,
	p *response.Principal,
	enrollmentID uuid.UUID,
) ([]response.QuizAttemptResultResponse, error) {
	enrollment, err := requireOwnedEnrollment(ctx, u.enrollmentRepo, p, enrollmentID)
	if err != nil {
		return nil, err
	}

	attempts, err := u.attemptRepo.ListByEnrollmentID(ctx, enrollment.ID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.QuizAttemptResultResponse, 0, len(attempts))
	for _, a := range attempts {
		res = append(res, *toQuizAttemptResultResponse(a))
	}
	return res, nil
}

// GetStudentQuizAttempt mengambil status atau hasil akhir satu percobaan kuis milik siswa.
func (u *QuizUsecase) GetStudentQuizAttempt(
	ctx context.Context,
	p *response.Principal,
	enrollmentID, attemptID uuid.UUID,
) (*response.QuizAttemptResultResponse, error) {
	enrollment, err := requireOwnedEnrollment(ctx, u.enrollmentRepo, p, enrollmentID)
	if err != nil {
		return nil, err
	}

	attempt, err := u.attemptRepo.FindByID(ctx, attemptID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	if attempt.EnrollmentID != enrollment.ID {
		return nil, apperr.NotFound()
	}

	return toQuizAttemptResultResponse(*attempt), nil
}

// requireOwnedQuiz memverifikasi bahwa kuis ada dan topik/ruang belajarnya dimiliki oleh guru.
func (u *QuizUsecase) requireOwnedQuiz(
	ctx context.Context,
	p *response.Principal,
	quizID uuid.UUID,
) (*entity.Quiz, error) {
	quiz, err := u.quizRepo.FindByID(ctx, quizID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if _, err := requireOwnedTopic(ctx, u.topicRepo, u.subjectRepo, u.spaceRepo, p, quiz.TopicID); err != nil {
		return nil, err
	}

	return quiz, nil
}

// requireOwnedQuizVersion memverifikasi kepemilikan guru atas versi kuis beserta kuis induknya.
func (u *QuizUsecase) requireOwnedQuizVersion(
	ctx context.Context,
	p *response.Principal,
	versionID uuid.UUID,
) (*entity.QuizVersion, *entity.Quiz, error) {
	version, err := u.versionRepo.FindByID(ctx, versionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, apperr.NotFound()
		}
		return nil, nil, apperr.Internal(err)
	}

	quiz, err := u.requireOwnedQuiz(ctx, p, version.QuizID)
	if err != nil {
		return nil, nil, err
	}

	return version, quiz, nil
}

// requireOwnedQuestion memverifikasi kepemilikan guru atas pertanyaan kuis.
func (u *QuizUsecase) requireOwnedQuestion(
	ctx context.Context,
	p *response.Principal,
	questionID uuid.UUID,
) (*entity.QuizQuestion, *entity.QuizVersion, error) {
	question, err := u.questionRepo.FindByID(ctx, questionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, apperr.NotFound()
		}
		return nil, nil, apperr.Internal(err)
	}

	version, _, err := u.requireOwnedQuizVersion(ctx, p, question.QuizVersionID)
	if err != nil {
		return nil, nil, err
	}

	return question, version, nil
}

// requireOwnedOption memverifikasi kepemilikan guru atas opsi jawaban kuis.
func (u *QuizUsecase) requireOwnedOption(
	ctx context.Context,
	p *response.Principal,
	optionID uuid.UUID,
) (*entity.QuizOption, *entity.QuizVersion, error) {
	option, err := u.optionRepo.FindByID(ctx, optionID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, nil, apperr.NotFound()
		}
		return nil, nil, apperr.Internal(err)
	}

	_, version, err := u.requireOwnedQuestion(ctx, p, option.QuestionID)
	if err != nil {
		return nil, nil, err
	}

	return option, version, nil
}

// topicHierarchyState mengembalikan learning_space_id induk dan status aktif seluruh rantai hierarki.
func (u *QuizUsecase) topicHierarchyState(ctx context.Context, topicID uuid.UUID) (uuid.UUID, bool, error) {
	topic, err := u.topicRepo.FindByID(ctx, topicID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return uuid.Nil, false, apperr.NotFound()
		}
		return uuid.Nil, false, apperr.Internal(err)
	}

	subject, err := u.subjectRepo.FindByID(ctx, topic.SubjectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return uuid.Nil, false, apperr.NotFound()
		}
		return uuid.Nil, false, apperr.Internal(err)
	}

	space, err := u.spaceRepo.FindByID(ctx, subject.LearningSpaceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return uuid.Nil, false, apperr.NotFound()
		}
		return uuid.Nil, false, apperr.Internal(err)
	}

	active := space.Status == "ACTIVE" && subject.Status == "ACTIVE" && topic.Status == "ACTIVE"
	return space.ID, active, nil
}

// buildTeacherQuestions memuat seluruh soal dan opsi jawaban (termasuk IsCorrect) untuk tampilan guru.
func (u *QuizUsecase) buildTeacherQuestions(ctx context.Context, versionID uuid.UUID) ([]response.TeacherQuizQuestionResponse, error) {
	questions, err := u.questionRepo.ListByVersionID(ctx, versionID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	questionIDs := make([]uuid.UUID, 0, len(questions))
	for _, q := range questions {
		questionIDs = append(questionIDs, q.ID)
	}

	options, err := u.optionRepo.ListByQuestionIDs(ctx, questionIDs)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	optsByQ := make(map[uuid.UUID][]entity.QuizOption, len(questions))
	for _, opt := range options {
		optsByQ[opt.QuestionID] = append(optsByQ[opt.QuestionID], opt)
	}

	return mapTeacherQuestions(questions, optsByQ), nil
}

func mapTeacherQuestions(questions []entity.QuizQuestion, optsByQ map[uuid.UUID][]entity.QuizOption) []response.TeacherQuizQuestionResponse {
	res := make([]response.TeacherQuizQuestionResponse, 0, len(questions))
	for _, q := range questions {
		rawOpts := optsByQ[q.ID]
		optResponses := make([]response.TeacherQuizOptionResponse, 0, len(rawOpts))
		for _, opt := range rawOpts {
			optResponses = append(optResponses, toTeacherQuizOptionResponse(opt))
		}
		res = append(res, response.TeacherQuizQuestionResponse{
			ID:           q.ID,
			PromptJSON:   q.PromptJSON,
			QuestionType: q.QuestionType,
			Points:       q.Points,
			Position:     q.Position,
			Options:      optResponses,
		})
	}
	return res
}

// normalizeJSONObject memvalidasi bahwa payload JSON berupa object `{...}` sesuai constraint database.
func normalizeJSONObject(raw json.RawMessage, fieldName string, allowEmptyDefault bool) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		if allowEmptyDefault {
			return json.RawMessage(`{}`), nil
		}
		return nil, apperr.BadRequest(fieldName + " tidak boleh kosong")
	}
	if !json.Valid(trimmed) || trimmed[0] != '{' {
		return nil, apperr.BadRequest(fieldName + " harus berupa objek JSON")
	}
	return json.RawMessage(trimmed), nil
}

// parseMaxAttempts membaca konfigurasi batas maksimum attempt dari settings_json versi kuis.
func parseMaxAttempts(settingsJSON json.RawMessage) *int {
	var parsed struct {
		MaxAttempts *int `json:"max_attempts"`
	}
	if err := json.Unmarshal(settingsJSON, &parsed); err != nil {
		return nil
	}
	return parsed.MaxAttempts
}

// parseMilliPoints mengubah string desimal numeric(12,3) menjadi integer satuan perseribu (milli-points)
// untuk menghindari kesalahan pembulatan floating-point saat menjumlahkan skor.
func parseMilliPoints(raw string) (int64, error) {
	s := strings.TrimSpace(raw)
	if s == "" || strings.HasPrefix(s, "-") {
		return 0, errors.New("invalid points")
	}
	s = strings.TrimPrefix(s, "+")

	parts := strings.Split(s, ".")
	if len(parts) > 2 || parts[0] == "" {
		return 0, errors.New("invalid points")
	}

	whole, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || whole < 0 || whole > 999999999 {
		return 0, errors.New("invalid points")
	}

	var frac int64
	if len(parts) == 2 {
		if parts[1] == "" || len(parts[1]) > 3 {
			return 0, errors.New("invalid points")
		}
		for _, ch := range parts[1] {
			if ch < '0' || ch > '9' {
				return 0, errors.New("invalid points")
			}
		}
		padded := parts[1] + strings.Repeat("0", 3-len(parts[1]))
		frac, err = strconv.ParseInt(padded, 10, 64)
		if err != nil {
			return 0, errors.New("invalid points")
		}
	}

	return whole*1000 + frac, nil
}

// formatMilliPoints memformat integer milli-points kembali ke string desimal 3 angka di belakang koma.
func formatMilliPoints(milli int64) string {
	return fmt.Sprintf("%d.%03d", milli/1000, milli%1000)
}

func toQuizResponse(q entity.Quiz) *response.QuizResponse {
	return &response.QuizResponse{
		ID:          q.ID,
		TopicID:     q.TopicID,
		Title:       q.Title,
		Description: q.Description,
		Status:      q.Status,
		CreatedAt:   q.CreatedAt,
		UpdatedAt:   q.UpdatedAt,
	}
}

func toTeacherQuizVersionResponse(v entity.QuizVersion, questions []response.TeacherQuizQuestionResponse) *response.TeacherQuizVersionResponse {
	return &response.TeacherQuizVersionResponse{
		ID:            v.ID,
		QuizID:        v.QuizID,
		VersionNumber: v.VersionNumber,
		Instructions:  v.Instructions,
		SettingsJSON:  v.SettingsJSON,
		Status:        v.Status,
		CreatedAt:     v.CreatedAt,
		PublishedAt:   v.PublishedAt,
		Questions:     questions,
	}
}

func toTeacherQuizOptionResponse(o entity.QuizOption) response.TeacherQuizOptionResponse {
	return response.TeacherQuizOptionResponse{
		ID:          o.ID,
		ContentJSON: o.ContentJSON,
		IsCorrect:   o.IsCorrect,
		Position:    o.Position,
	}
}

func toQuizAttemptResultResponse(a entity.QuizAttempt) *response.QuizAttemptResultResponse {
	return &response.QuizAttemptResultResponse{
		ID:              a.ID,
		EnrollmentID:    a.EnrollmentID,
		QuizVersionID:   a.QuizVersionID,
		AttemptNumber:   a.AttemptNumber,
		ClientAttemptID: a.ClientAttemptID,
		Status:          a.Status,
		Score:           a.Score,
		MaxScore:        a.MaxScore,
		StartedAt:       a.StartedAt,
		SubmittedAt:     a.SubmittedAt,
	}
}
