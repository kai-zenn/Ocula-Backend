package handler

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	respdto "ocula-backend/internal/dto/response"
	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/repository"
)

type HealthHandler struct {
	pinger repository.Pinger
}

func NewHealthHandler(pinger repository.Pinger) *HealthHandler {
	return &HealthHandler{pinger: pinger}
}

func (h *HealthHandler) Healthz(c *gin.Context) {
	response.Data(c, http.StatusOK, respdto.StatusResponse{Status: "ok"})
}

func (h *HealthHandler) Readyz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	if err := h.pinger.Ping(ctx); err != nil {
		slog.Warn("readiness check failed", "request_id", c.GetString(response.RequestIDContextKey), "error", err)
		response.Data(c, http.StatusServiceUnavailable, respdto.StatusResponse{Status: "unavailable"})
		return
	}
	response.Data(c, http.StatusOK, respdto.StatusResponse{Status: "ready"})
}
