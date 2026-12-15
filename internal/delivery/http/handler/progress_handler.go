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

type ProgressHandler struct {
	progress usecase.IProgressUsecase
}

func NewProgressHandler(progress usecase.IProgressUsecase) *ProgressHandler {
	return &ProgressHandler{progress: progress}
}

func (h *ProgressHandler) RecordMaterialProgress(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	var req reqdto.UpdateMaterialProgressRequest
	if err := bindJSON(c, &req); err != nil {
		response.Error(c, err)
		return
	}

	result, err := h.progress.RecordMaterialProgress(c.Request.Context(), principal, enrollmentID, materialID, req)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

func (h *ProgressHandler) GetMaterialProgress(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	materialID, ok := parseUUIDParam(c, "materialId")
	if !ok {
		return
	}

	result, err := h.progress.GetMaterialProgress(c.Request.Context(), principal, enrollmentID, materialID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

func (h *ProgressHandler) GetStudentProgress(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	result, err := h.progress.GetStudentProgress(c.Request.Context(), principal, enrollmentID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

func (h *ProgressHandler) GetSpaceSummary(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	spaceID, ok := parseUUIDParam(c, "id")
	if !ok {
		return
	}

	result, err := h.progress.GetSpaceSummary(c.Request.Context(), principal, spaceID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}

func (h *ProgressHandler) GetEnrollmentDetail(c *gin.Context) {
	principal, ok := middleware.PrincipalFrom(c)
	if !ok {
		response.Error(c, apperr.Unauthenticated())
		return
	}

	enrollmentID, ok := parseUUIDParam(c, "enrollmentId")
	if !ok {
		return
	}

	result, err := h.progress.GetEnrollmentDetail(c.Request.Context(), principal, enrollmentID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Data(c, http.StatusOK, result)
}
