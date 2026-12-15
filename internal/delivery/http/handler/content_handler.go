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

type ContentHandler struct {
	content usecase.IContentUsecase
}

func NewContentHandler(content usecase.IContentUsecase) *ContentHandler {
	return &ContentHandler{content: content}
}

// TEACHER — Subject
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

// TEACHER — TOPIC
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

// TEACHER — MATERIAL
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

// STUDENT — READ CONTENT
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
