package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ocula-backend/internal/delivery/http/middleware"
	reqdto "ocula-backend/internal/dto/request"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/usecase"
)

// ContentHandler menangani endpoint HTTP untuk pengelolaan dan pembacaan kurikulum (subject, topic, material).
type ContentHandler struct {
	content usecase.IContentUsecase
}

// NewContentHandler membuat instance ContentHandler beserta use case kontennya.
func NewContentHandler(content usecase.IContentUsecase) *ContentHandler {
	return &ContentHandler{content: content}
}

// CreateSubject membuat mata pelajaran baru di dalam ruang belajar milik guru.
func (h *ContentHandler) CreateSubject(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	spaceID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var req reqdto.CreateSubjectRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.content.CreateSubject(c.Request.Context(), principal, spaceID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListSubjects mengambil daftar mata pelajaran dalam ruang belajar milik guru.
func (h *ContentHandler) ListSubjects(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	spaceID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result, err := h.content.ListSubjects(c.Request.Context(), principal, spaceID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// UpdateSubject memperbarui data atau status mata pelajaran milik guru.
func (h *ContentHandler) UpdateSubject(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	subjectID, ok := parseUUIDParam(c, "subjectId")
	if !ok {
		return
	}

	var req reqdto.UpdateSubjectRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.content.UpdateSubject(c.Request.Context(), principal, subjectID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// CreateTopic membuat topik baru di dalam mata pelajaran milik guru.
func (h *ContentHandler) CreateTopic(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	subjectID, ok := parseUUIDParam(c, "subjectId")
	if !ok {
		return
	}

	var req reqdto.CreateTopicRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.content.CreateTopic(c.Request.Context(), principal, subjectID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListTopics mengambil daftar topik dalam mata pelajaran milik guru.
func (h *ContentHandler) ListTopics(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	subjectID, ok := parseUUIDParam(c, "subjectId")
	if !ok {
		return
	}

	result, err := h.content.ListTopics(c.Request.Context(), principal, subjectID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// UpdateTopic memperbarui data atau status topik milik guru.
func (h *ContentHandler) UpdateTopic(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	var req reqdto.UpdateTopicRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.content.UpdateTopic(c.Request.Context(), principal, topicID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// CreateMaterial membuat materi pembelajaran baru berstatus DRAFT di dalam topik milik guru.
func (h *ContentHandler) CreateMaterial(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	var req reqdto.CreateMaterialRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.content.CreateMaterial(c.Request.Context(), principal, topicID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListTeacherMaterials mengambil seluruh materi dalam topik milik guru.
func (h *ContentHandler) ListTeacherMaterials(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	result, err := h.content.ListTeacherMaterials(c.Request.Context(), principal, topicID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// GetTeacherMaterial mengambil detail materi tertentu milik guru.
func (h *ContentHandler) GetTeacherMaterial(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	result, err := h.content.GetTeacherMaterial(c.Request.Context(), principal, materialID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// UpdateMaterial memperbarui isi materi DRAFT atau mengarsipkan materi milik guru.
func (h *ContentHandler) UpdateMaterial(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	var req reqdto.UpdateMaterialRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.content.UpdateMaterial(c.Request.Context(), principal, materialID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// PublishMaterial mempublikasikan materi DRAFT agar dapat diakses oleh siswa.
func (h *ContentHandler) PublishMaterial(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	result, err := h.content.PublishMaterial(c.Request.Context(), principal, materialID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// ListStudentSubjects mengambil daftar mata pelajaran aktif dalam ruang belajar yang diikuti siswa.
func (h *ContentHandler) ListStudentSubjects(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	spaceID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result, err := h.content.ListStudentSubjects(c.Request.Context(), principal, spaceID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// ListStudentTopics mengambil daftar topik aktif dalam mata pelajaran yang diikuti siswa.
func (h *ContentHandler) ListStudentTopics(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	subjectID, ok := parseUUIDParam(c, "subjectId")
	if !ok {
		return
	}

	result, err := h.content.ListStudentTopics(c.Request.Context(), principal, subjectID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// ListStudentMaterials mengambil daftar materi terbit dalam topik yang diikuti siswa.
func (h *ContentHandler) ListStudentMaterials(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	topicID, ok := parseUUIDParam(c, "topicId")
	if !ok {
		return
	}

	result, err := h.content.ListStudentMaterials(c.Request.Context(), principal, topicID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// GetStudentMaterial mengambil detail materi berstatus PUBLISHED untuk dibaca siswa.
func (h *ContentHandler) GetStudentMaterial(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	result, err := h.content.GetStudentMaterial(c.Request.Context(), principal, materialID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}
