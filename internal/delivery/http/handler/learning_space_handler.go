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

// LearningSpaceHandler menangani endpoint HTTP untuk pengelolaan ruang belajar dan kode undangan.
type LearningSpaceHandler struct {
	ls usecase.ILearningSpaceUsecase
}

// NewLearningSpaceHandler membuat instance LearningSpaceHandler beserta use case ruang belajarnya.
func NewLearningSpaceHandler(ls usecase.ILearningSpaceUsecase) *LearningSpaceHandler {
	return &LearningSpaceHandler{ls: ls}
}

// Create membuat ruang belajar baru untuk guru yang sedang terautentikasi.
func (h *LearningSpaceHandler) Create(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	var req reqdto.CreateLearningSpaceRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.ls.Create(c.Request.Context(), principal, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListMine mengembalikan daftar ruang belajar milik guru atau yang diikuti oleh siswa.
func (h *LearningSpaceHandler) ListMine(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	result, err := h.ls.ListMine(c.Request.Context(), principal)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// GetByID mengambil detail ruang belajar tertentu milik guru.
func (h *LearningSpaceHandler) GetByID(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	idSpace, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result, err := h.ls.GetByID(c.Request.Context(), principal, idSpace)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// Update memperbarui nama, deskripsi, atau status ruang belajar milik guru.
func (h *LearningSpaceHandler) Update(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	idSpace, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var req reqdto.UpdateLearningSpaceRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.ls.Update(c.Request.Context(), principal, idSpace, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// CreateJoinCode membuat kode undangan baru untuk ruang belajar milik guru.
func (h *LearningSpaceHandler) CreateJoinCode(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	idSpace, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	var req reqdto.CreateJoinCodeRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.ls.CreateJoinCode(c.Request.Context(), principal, idSpace, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListJoinCodes mengambil seluruh kode undangan yang ada pada ruang belajar milik guru.
func (h *LearningSpaceHandler) ListJoinCodes(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	idSpace, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result, err := h.ls.ListJoinCodes(c.Request.Context(), principal, idSpace)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// RevokeJoinCode mencabut kode undangan tertentu pada ruang belajar milik guru.
func (h *LearningSpaceHandler) RevokeJoinCode(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}
	spaceID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	codeID, ok := parseUUIDParam(c, "codeId")
	if !ok {
		return
	}

	if err := h.ls.RevokeJoinCode(c.Request.Context(), principal, spaceID, codeID); err != nil {
		response.Error(c, err)
		return
	}

	response.NoContent(c)
}
