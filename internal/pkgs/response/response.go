package response

import (
	"log/slog"
	"math"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"ocula-backend/internal/pkgs/apperr"
)

// RequestIDContextKey adalah kunci konteks Gin untuk menyimpan ID pelacakan tiap permintaan HTTP.
const RequestIDContextKey = "request_id"

// errorBody merepresentasikan struktur JSON error standar yang dikirimkan ke client.
type errorBody struct {
	Code      string          `json:"code"`
	Message   string          `json:"message"`
	Details   []apperr.Detail `json:"details,omitempty"`
	RequestID string          `json:"request_id,omitempty"`
}

// Data mengirimkan respons JSON sukses yang dibungkus di dalam key "data".
func Data(c *gin.Context, status int, data any) {
	c.JSON(status, gin.H{"data": data})
}

// NoContent mengirimkan respons HTTP 204 tanpa body.
func NoContent(c *gin.Context) {
	c.Status(http.StatusNoContent)
	c.Writer.WriteHeaderNow()
}

// Error memetakan error menjadi respons JSON terstruktur, mencatat log server untuk status >= 500, dan menghentikan eksekusi handler.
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
