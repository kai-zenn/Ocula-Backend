package response

import (
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ocula-backend/internal/pkgs/apperr"
)

const RequestIDContextKey = "request_id"

type errorBody struct {
	Code      string          `json:"code"`
	Message   string          `json:"message"`
	Details   []apperr.Detail `json:"details,omitempty"`
	RequestID string          `json:"request_id,omitempty"`
}

func Data(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow()
}

func Error(c *gin.Context, err error) {
	appErr, ok := apperr.As(err)
	if !ok {
		appErr = apperr.Internal(err)
	}
	requestID := c.GetString(RequestIDContextKey)

	if appErr.Status >= http.StatusInternalServerError {
		slog.Error("request failed",
			"request_id", requestID,
			"code", string(appErr.Code),
			"error", appErr.Error(),
		)
	}
	if appErr.RetryAfter > 0 {
		c.Header("Retry-After", strconv.Itoa(int(math.Ceil(appErr.RetryAfter.Seconds()))))
	}

	c.AbortWithStatusJSON(appErr.Status, gin.H{"error": errorBody{
		Code:      string(appErr.Code),
		Message:   appErr.Message,
		Details:   appErr.Details,
		RequestID: requestID,
	}})
}
