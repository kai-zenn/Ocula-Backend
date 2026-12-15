package usecase

import (
	"bytes"
	"context"
	"encoding/json"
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

// IContentUsecase mendefinisikan operasi bisnis pengelolaan dan pembacaan subject, topic, serta material.
type IContentUsecase interface {
	CreateSubject(ctx context.Context, p *response.Principal, spaceID uuid.UUID, req request.CreateSubjectRequest) (*response.SubjectResponse, error)
	ListSubjects(ctx context.Context, p *response.Principal, spaceID uuid.UUID) ([]response.SubjectResponse, error)
	UpdateSubject(ctx context.Context, p *response.Principal, subjectID uuid.UUID, req request.UpdateSubjectRequest) (*response.SubjectResponse, error)
	CreateTopic(ctx context.Context, p *response.Principal, subjectID uuid.UUID, req request.CreateTopicRequest) (*response.TopicResponse, error)
	ListTopics(ctx context.Context, p *response.Principal, subjectID uuid.UUID) ([]response.TopicResponse, error)
	UpdateTopic(ctx context.Context, p *response.Principal, topicID uuid.UUID, req request.UpdateTopicRequest) (*response.TopicResponse, error)
	CreateMaterial(ctx context.Context, p *response.Principal, topicID uuid.UUID, req request.CreateMaterialRequest) (*response.MaterialResponse, error)
	ListTeacherMaterials(ctx context.Context, p *response.Principal, topicID uuid.UUID) ([]response.MaterialResponse, error)
	GetTeacherMaterial(ctx context.Context, p *response.Principal, materialID uuid.UUID) (*response.MaterialResponse, error)
	UpdateMaterial(ctx context.Context, p *response.Principal, materialID uuid.UUID, req request.UpdateMaterialRequest) (*response.MaterialResponse, error)
	PublishMaterial(ctx context.Context, p *response.Principal, materialID uuid.UUID) (*response.MaterialResponse, error)

	ListStudentSubjects(ctx context.Context, p *response.Principal, spaceID uuid.UUID) ([]response.SubjectResponse, error)
	ListStudentTopics(ctx context.Context, p *response.Principal, subjectID uuid.UUID) ([]response.TopicResponse, error)
	ListStudentMaterials(ctx context.Context, p *response.Principal, topicID uuid.UUID) ([]response.MaterialResponse, error)
	GetStudentMaterial(ctx context.Context, p *response.Principal, materialID uuid.UUID) (*response.MaterialResponse, error)
}

// ContentUsecase mengimplementasikan pengelolaan kurikulum guru dan akses materi terbit untuk siswa.
type ContentUsecase struct {
	spaceRepo      repository.ILearningSpaceRepository
	enrollmentRepo repository.IEnrollmentRepository
	subjectRepo    repository.ISubjectRepository
	topicRepo      repository.ITopicRepository
	materialRepo   repository.IMaterialRepository
	now            func() time.Time
}

// NewContentUsecase membuat instance ContentUsecase beserta dependensi repositorinya.
func NewContentUsecase(
	spaceRepo repository.ILearningSpaceRepository,
	enrollmentRepo repository.IEnrollmentRepository,
	subjectRepo repository.ISubjectRepository,
	topicRepo repository.ITopicRepository,
	materialRepo repository.IMaterialRepository,
	now ...func() time.Time,
) IContentUsecase {
	clock := time.Now
	if len(now) > 0 && now[0] != nil {
		clock = now[0]
	}
	return &ContentUsecase{
		spaceRepo:      spaceRepo,
		enrollmentRepo: enrollmentRepo,
		subjectRepo:    subjectRepo,
		topicRepo:      topicRepo,
		materialRepo:   materialRepo,
		now:            func() time.Time { return clock().UTC() },
	}
}

var _ IContentUsecase = (*ContentUsecase)(nil)

// CreateSubject membuat mata pelajaran baru berstatus ACTIVE di dalam ruang belajar milik guru.
func (u *ContentUsecase) CreateSubject(
	ctx context.Context,
	p *response.Principal,
	spaceID uuid.UUID,
	req request.CreateSubjectRequest,
) (*response.SubjectResponse, error) {
	space, err := requireOwnedSpace(ctx, u.spaceRepo, p, spaceID)
	if err != nil {
		return nil, err
	}
	if space.Status != "ACTIVE" {
		return nil, apperr.BadRequest("ruang belajar sudah diarsipkan")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, apperr.BadRequest("judul mata pelajaran tidak boleh kosong")
	}

	now := u.now()
	subject := &entity.Subject{
		ID:              uuid.New(),
		LearningSpaceID: space.ID,
		Title:           title,
		Description:     normalizeOptionalString(req.Description),
		Position:        req.Position,
		Status:          "ACTIVE",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	if err := u.subjectRepo.Create(ctx, subject); err != nil {
		return nil, apperr.Internal(err)
	}

	return toSubjectResponse(*subject), nil
}

// ListSubjects mengambil seluruh mata pelajaran dalam ruang belajar milik guru (termasuk yang diarsipkan).
func (u *ContentUsecase) ListSubjects(
	ctx context.Context,
	p *response.Principal,
	spaceID uuid.UUID,
) ([]response.SubjectResponse, error) {
	if _, err := requireOwnedSpace(ctx, u.spaceRepo, p, spaceID); err != nil {
		return nil, err
	}

	subjects, err := u.subjectRepo.ListByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.SubjectResponse, 0, len(subjects))
	for _, s := range subjects {
		res = append(res, *toSubjectResponse(s))
	}
	return res, nil
}

// UpdateSubject memperbarui judul, deskripsi, posisi urutan, atau status mata pelajaran milik guru.
func (u *ContentUsecase) UpdateSubject(
	ctx context.Context,
	p *response.Principal,
	subjectID uuid.UUID,
	req request.UpdateSubjectRequest,
) (*response.SubjectResponse, error) {
	subject, err := requireOwnedSubject(ctx, u.subjectRepo, u.spaceRepo, p, subjectID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, apperr.BadRequest("judul mata pelajaran tidak boleh kosong")
		}
		subject.Title = title
	}
	if req.Description.Set {
		if !req.Description.Valid {
			subject.Description = nil
		} else {
			subject.Description = normalizeOptionalString(&req.Description.Value)
		}
	}
	if req.Position != nil {
		if *req.Position < 0 {
			return nil, apperr.BadRequest("urutan tidak boleh negatif")
		}
		subject.Position = *req.Position
	}
	if req.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*req.Status))
		if status != "ACTIVE" && status != "ARCHIVED" {
			return nil, apperr.BadRequest("status hanya bisa ACTIVE atau ARCHIVED")
		}
		subject.Status = status
	}

	subject.UpdatedAt = u.now()
	if err := u.subjectRepo.Update(ctx, subject); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	return toSubjectResponse(*subject), nil
}

// CreateTopic membuat topik baru berstatus ACTIVE di dalam mata pelajaran milik guru.
func (u *ContentUsecase) CreateTopic(
	ctx context.Context,
	p *response.Principal,
	subjectID uuid.UUID,
	req request.CreateTopicRequest,
) (*response.TopicResponse, error) {
	subject, err := requireOwnedSubject(ctx, u.subjectRepo, u.spaceRepo, p, subjectID)
	if err != nil {
		return nil, err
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
		return nil, apperr.BadRequest("judul topik tidak boleh kosong")
	}

	now := u.now()
	topic := &entity.Topic{
		ID:          uuid.New(),
		SubjectID:   subject.ID,
		Title:       title,
		Description: normalizeOptionalString(req.Description),
		Position:    req.Position,
		Status:      "ACTIVE",
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	if err := u.topicRepo.Create(ctx, topic); err != nil {
		return nil, apperr.Internal(err)
	}

	return toTopicResponse(*topic), nil
}

// ListTopics mengambil seluruh daftar topik di bawah mata pelajaran milik guru.
func (u *ContentUsecase) ListTopics(
	ctx context.Context,
	p *response.Principal,
	subjectID uuid.UUID,
) ([]response.TopicResponse, error) {
	if _, err := requireOwnedSubject(ctx, u.subjectRepo, u.spaceRepo, p, subjectID); err != nil {
		return nil, err
	}

	topics, err := u.topicRepo.ListBySubjectID(ctx, subjectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.TopicResponse, 0, len(topics))
	for _, t := range topics {
		res = append(res, *toTopicResponse(t))
	}
	return res, nil
}

// UpdateTopic memperbarui judul, deskripsi, posisi urutan, atau status topik milik guru.
func (u *ContentUsecase) UpdateTopic(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
	req request.UpdateTopicRequest,
) (*response.TopicResponse, error) {
	topic, err := requireOwnedTopic(ctx, u.topicRepo, u.subjectRepo, u.spaceRepo, p, topicID)
	if err != nil {
		return nil, err
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, apperr.BadRequest("judul topik tidak boleh kosong")
		}
		topic.Title = title
	}
	if req.Description.Set {
		if !req.Description.Valid {
			topic.Description = nil
		} else {
			topic.Description = normalizeOptionalString(&req.Description.Value)
		}
	}
	if req.Position != nil {
		if *req.Position < 0 {
			return nil, apperr.BadRequest("urutan tidak boleh negatif")
		}
		topic.Position = *req.Position
	}
	if req.Status != nil {
		status := strings.ToUpper(strings.TrimSpace(*req.Status))
		if status != "ACTIVE" && status != "ARCHIVED" {
			return nil, apperr.BadRequest("status hanya bisa ACTIVE atau ARCHIVED")
		}
		topic.Status = status
	}

	topic.UpdatedAt = u.now()
	if err := u.topicRepo.Update(ctx, topic); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	return toTopicResponse(*topic), nil
}

// CreateMaterial membuat materi pembelajaran baru berstatus DRAFT di dalam topik milik guru.
func (u *ContentUsecase) CreateMaterial(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
	req request.CreateMaterialRequest,
) (*response.MaterialResponse, error) {
	topic, err := requireOwnedTopic(ctx, u.topicRepo, u.subjectRepo, u.spaceRepo, p, topicID)
	if err != nil {
		return nil, err
	}
	if topic.Status != "ACTIVE" {
		return nil, apperr.BadRequest("topik sudah diarsipkan")
	}

	subject, err := u.subjectRepo.FindByID(ctx, topic.SubjectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if subject.Status != "ACTIVE" {
		return nil, apperr.BadRequest("mata pelajaran sudah diarsipkan")
	}

	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, apperr.BadRequest("judul materi tidak boleh kosong")
	}

	contentJSON, err := normalizeContentJSON(req.ContentJSON, true)
	if err != nil {
		return nil, err
	}

	now := u.now()
	material := &entity.Material{
		ID:                uuid.New(),
		TopicID:           topic.ID,
		Title:             title,
		Description:       normalizeOptionalString(req.Description),
		ContentJSON:       contentJSON,
		Position:          req.Position,
		PublicationStatus: "DRAFT",
		PublishedAt:       nil,
		CreatedAt:         now,
		UpdatedAt:         now,
	}

	if err := u.materialRepo.Create(ctx, material); err != nil {
		return nil, apperr.Internal(err)
	}

	return toMaterialResponse(*material), nil
}

// ListTeacherMaterials mengambil seluruh materi (DRAFT, PUBLISHED, ARCHIVED) pada topik milik guru.
func (u *ContentUsecase) ListTeacherMaterials(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
) ([]response.MaterialResponse, error) {
	if _, err := requireOwnedTopic(ctx, u.topicRepo, u.subjectRepo, u.spaceRepo, p, topicID); err != nil {
		return nil, err
	}

	materials, err := u.materialRepo.ListByTopicID(ctx, topicID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.MaterialResponse, 0, len(materials))
	for _, m := range materials {
		res = append(res, *toMaterialResponse(m))
	}
	return res, nil
}

// GetTeacherMaterial mengambil detail satu materi milik guru beserta konten JSON lengkapnya.
func (u *ContentUsecase) GetTeacherMaterial(
	ctx context.Context,
	p *response.Principal,
	materialID uuid.UUID,
) (*response.MaterialResponse, error) {
	material, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, materialID)
	if err != nil {
		return nil, err
	}

	return toMaterialResponse(*material), nil
}

// UpdateMaterial memperbarui isi materi selama masih DRAFT atau mengarsipkan materi menjadi ARCHIVED.
func (u *ContentUsecase) UpdateMaterial(
	ctx context.Context,
	p *response.Principal,
	materialID uuid.UUID,
	req request.UpdateMaterialRequest,
) (*response.MaterialResponse, error) {
	material, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, materialID)
	if err != nil {
		return nil, err
	}

	hasContentEdit := req.Title != nil || req.Description.Set || len(req.ContentJSON) > 0 || req.Position != nil
	if hasContentEdit && material.PublicationStatus != "DRAFT" {
		return nil, apperr.Conflict("materi yang sudah dipublikasikan atau diarsipkan tidak dapat diubah")
	}

	if req.Title != nil {
		title := strings.TrimSpace(*req.Title)
		if title == "" {
			return nil, apperr.BadRequest("judul materi tidak boleh kosong")
		}
		material.Title = title
	}
	if req.Description.Set {
		if !req.Description.Valid {
			material.Description = nil
		} else {
			material.Description = normalizeOptionalString(&req.Description.Value)
		}
	}
	if len(req.ContentJSON) > 0 {
		contentJSON, err := normalizeContentJSON(req.ContentJSON, false)
		if err != nil {
			return nil, err
		}
		material.ContentJSON = contentJSON
	}
	if req.Position != nil {
		if *req.Position < 0 {
			return nil, apperr.BadRequest("urutan tidak boleh negatif")
		}
		material.Position = *req.Position
	}
	if req.PublicationStatus != nil {
		target := strings.ToUpper(strings.TrimSpace(*req.PublicationStatus))
		if target != "ARCHIVED" {
			return nil, apperr.BadRequest("publication_status pada PATCH hanya mendukung ARCHIVED")
		}
		if material.PublicationStatus == "ARCHIVED" {
			return nil, apperr.Conflict("materi sudah diarsipkan")
		}
		material.PublicationStatus = "ARCHIVED"
		material.PublishedAt = nil
	}

	material.UpdatedAt = u.now()
	if err := u.materialRepo.Update(ctx, material); err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	return toMaterialResponse(*material), nil
}

// PublishMaterial mempublikasikan materi berstatus DRAFT menjadi PUBLISHED agar dapat diakses siswa.
func (u *ContentUsecase) PublishMaterial(
	ctx context.Context,
	p *response.Principal,
	materialID uuid.UUID,
) (*response.MaterialResponse, error) {
	material, err := requireOwnedMaterial(ctx, u.materialRepo, u.topicRepo, u.subjectRepo, u.spaceRepo, p, materialID)
	if err != nil {
		return nil, err
	}
	if material.PublicationStatus != "DRAFT" {
		return nil, apperr.Conflict("hanya materi berstatus DRAFT yang dapat dipublikasikan")
	}

	now := u.now()
	if err := u.materialRepo.Publish(ctx, material.ID, now); err != nil {
		if errors.Is(err, repository.ErrConflict) {
			return nil, apperr.Conflict("hanya materi berstatus DRAFT yang dapat dipublikasikan")
		}
		return nil, apperr.Internal(err)
	}

	material.PublicationStatus = "PUBLISHED"
	material.PublishedAt = &now
	material.UpdatedAt = now
	return toMaterialResponse(*material), nil
}

// ListStudentSubjects mengambil daftar mata pelajaran ACTIVE pada ruang belajar tempat siswa terdaftar aktif.
func (u *ContentUsecase) ListStudentSubjects(
	ctx context.Context,
	p *response.Principal,
	spaceID uuid.UUID,
) ([]response.SubjectResponse, error) {
	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, spaceID); err != nil {
		return nil, err
	}

	space, err := u.spaceRepo.FindByID(ctx, spaceID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}
	if space.Status != "ACTIVE" {
		return nil, apperr.NotFound()
	}

	subjects, err := u.subjectRepo.ListActiveByLearningSpaceID(ctx, spaceID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.SubjectResponse, 0, len(subjects))
	for _, s := range subjects {
		res = append(res, *toSubjectResponse(s))
	}
	return res, nil
}

// ListStudentTopics mengambil daftar topik ACTIVE dalam mata pelajaran yang dapat diakses siswa.
func (u *ContentUsecase) ListStudentTopics(
	ctx context.Context,
	p *response.Principal,
	subjectID uuid.UUID,
) ([]response.TopicResponse, error) {
	subject, err := u.subjectRepo.FindByID(ctx, subjectID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, subject.LearningSpaceID); err != nil {
		return nil, err
	}
	if subject.Status != "ACTIVE" {
		return nil, apperr.NotFound()
	}

	topics, err := u.topicRepo.ListActiveBySubjectID(ctx, subjectID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.TopicResponse, 0, len(topics))
	for _, t := range topics {
		res = append(res, *toTopicResponse(t))
	}
	return res, nil
}

// ListStudentMaterials mengambil daftar materi berstatus PUBLISHED dalam topik aktif untuk siswa.
func (u *ContentUsecase) ListStudentMaterials(
	ctx context.Context,
	p *response.Principal,
	topicID uuid.UUID,
) ([]response.MaterialResponse, error) {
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

	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, subject.LearningSpaceID); err != nil {
		return nil, err
	}
	if subject.Status != "ACTIVE" || topic.Status != "ACTIVE" {
		return nil, apperr.NotFound()
	}

	materials, err := u.materialRepo.ListPublishedByTopicID(ctx, topicID)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	res := make([]response.MaterialResponse, 0, len(materials))
	for _, m := range materials {
		res = append(res, *toMaterialResponse(m))
	}
	return res, nil
}

// GetStudentMaterial mengambil detail materi berstatus PUBLISHED jika siswa terdaftar aktif di ruang belajarnya.
func (u *ContentUsecase) GetStudentMaterial(
	ctx context.Context,
	p *response.Principal,
	materialID uuid.UUID,
) (*response.MaterialResponse, error) {
	material, err := u.materialRepo.FindByID(ctx, materialID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, apperr.NotFound()
		}
		return nil, apperr.Internal(err)
	}

	topic, err := u.topicRepo.FindByID(ctx, material.TopicID)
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

	if _, err := requireActiveEnrollment(ctx, u.enrollmentRepo, p, subject.LearningSpaceID); err != nil {
		return nil, err
	}
	if subject.Status != "ACTIVE" || topic.Status != "ACTIVE" || material.PublicationStatus != "PUBLISHED" {
		return nil, apperr.NotFound()
	}

	return toMaterialResponse(*material), nil
}

// normalizeOptionalString membersihkan spasi berlebih dan mengembalikan nil jika string kosong.
func normalizeOptionalString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return nil
	}
	return &trimmed
}

// normalizeContentJSON memvalidasi bahwa payload content_json merupakan objek JSON yang sah.
func normalizeContentJSON(raw json.RawMessage, allowEmptyDefault bool) (json.RawMessage, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		if allowEmptyDefault {
			return json.RawMessage(`{}`), nil
		}
		return nil, apperr.BadRequest("content_json tidak boleh kosong")
	}
	if !json.Valid(trimmed) || trimmed[0] != '{' {
		return nil, apperr.BadRequest("content_json harus berupa objek JSON")
	}
	return json.RawMessage(trimmed), nil
}

// toSubjectResponse memetakan entity Subject menjadi DTO SubjectResponse.
func toSubjectResponse(s entity.Subject) *response.SubjectResponse {
	return &response.SubjectResponse{
		ID:              s.ID,
		LearningSpaceID: s.LearningSpaceID,
		Title:           s.Title,
		Description:     s.Description,
		Position:        s.Position,
		Status:          s.Status,
		CreatedAt:       s.CreatedAt,
		UpdatedAt:       s.UpdatedAt,
	}
}

// toTopicResponse memetakan entity Topic menjadi DTO TopicResponse.
func toTopicResponse(t entity.Topic) *response.TopicResponse {
	return &response.TopicResponse{
		ID:          t.ID,
		SubjectID:   t.SubjectID,
		Title:       t.Title,
		Description: t.Description,
		Position:    t.Position,
		Status:      t.Status,
		CreatedAt:   t.CreatedAt,
		UpdatedAt:   t.UpdatedAt,
	}
}

// toMaterialResponse memetakan entity Material menjadi DTO MaterialResponse.
func toMaterialResponse(m entity.Material) *response.MaterialResponse {
	return &response.MaterialResponse{
		ID:                m.ID,
		TopicID:           m.TopicID,
		Title:             m.Title,
		Description:       m.Description,
		ContentJSON:       m.ContentJSON,
		Position:          m.Position,
		PublicationStatus: m.PublicationStatus,
		PublishedAt:       m.PublishedAt,
		CreatedAt:         m.CreatedAt,
		UpdatedAt:         m.UpdatedAt,
	}
}
