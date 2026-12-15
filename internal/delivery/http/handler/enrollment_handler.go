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

// EnrollmentHandler menangani endpoint HTTP untuk pendaftaran, riwayat, dan pengelolaan anggota ruang belajar.
type EnrollmentHandler struct {
	enrollment usecase.IEnrollmentUsecase
}

// NewEnrollmentHandler membuat instance EnrollmentHandler beserta use case enrollment-nya.
func NewEnrollmentHandler(enrollment usecase.IEnrollmentUsecase) *EnrollmentHandler {
	return &EnrollmentHandler{enrollment: enrollment}
}

// Join memproses permintaan siswa bergabung ke ruang belajar menggunakan kode undangan.
func (h *EnrollmentHandler) Join(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	var req reqdto.JoinLearningSpaceRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.enrollment.Join(c.Request.Context(), principal, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusCreated, result)
}

// ListMine mengembalikan seluruh riwayat keikutsertaan ruang belajar milik siswa.
func (h *EnrollmentHandler) ListMine(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	result, err := h.enrollment.ListMine(c.Request.Context(), principal)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// Leave memproses permintaan siswa keluar dari ruang belajar yang sedang diikuti.
func (h *EnrollmentHandler) Leave(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	result, err := h.enrollment.Leave(c.Request.Context(), principal, enrollmentID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// ListBySpace mengembalikan daftar siswa yang terdaftar pada ruang belajar milik guru.
func (h *EnrollmentHandler) ListBySpace(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	spaceID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result, err := h.enrollment.ListBySpace(c.Request.Context(), principal, spaceID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

// Remove memproses permintaan guru mengeluarkan siswa dari ruang belajarnya.
func (h *EnrollmentHandler) Remove(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	result, err := h.enrollment.Remove(c.Request.Context(), principal, enrollmentID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}
