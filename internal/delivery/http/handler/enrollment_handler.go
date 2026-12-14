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

type EnrollmentHandler struct {
	enrollment usecase.IEnrollmentUsecase
}

func NewEnrollmentHandler(enrollment usecase.IEnrollmentUsecase) *EnrollmentHandler {
	return &EnrollmentHandler{enrollment: enrollment}
}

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
