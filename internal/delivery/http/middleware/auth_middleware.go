package middleware

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	dtoresponse "ocula-backend/internal/dto/response"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/ratelimit"
	"ocula-backend/internal/pkgs/response"
)

const (
	HeaderRequestID = "X-Request-ID"

	principalContextKey = "auth_principal"
	maxBearerLength     = 4096
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(HeaderRequestID)
		if !validRequestID(id) {
			id = uuid.NewString()
		}
		c.Set(response.RequestIDContextKey, id)
		c.Header(HeaderRequestID, id)
		c.Next()
	}
}

func validRequestID(id string) bool {
	if len(id) < 8 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_', r == '.':
		default:
			return false
		}
	}
	return true
}

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()

		route := c.FullPath()
		switch route {
		case "/healthz", "/readyz", "/api/v1/healthz", "/api/v1/readyz":
			return
		case "":
			route = "unmatched"
		}

		status := c.Writer.Status()
		level := slog.LevelInfo
		switch {
		case status >= http.StatusInternalServerError:
			level = slog.LevelError
		case status >= http.StatusBadRequest:
			level = slog.LevelWarn
		}
		slog.LogAttrs(c.Request.Context(), level, "http request",
			slog.String("request_id", c.GetString(response.RequestIDContextKey)),
			slog.String("method", c.Request.Method),
			slog.String("route", route),
			slog.Int("status", status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.String("client_ip", c.ClientIP()),
		)
	}
}

func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		slog.Error("panic recovered",
			"request_id", c.GetString(response.RequestIDContextKey),
			"panic", fmt.Sprint(recovered),
		)
		response.Error(c, apperr.Internal(nil))
	})
}

func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Next()
	}
}

func BodyLimit(max int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > max {
			response.Error(c, apperr.PayloadTooLarge())
			return
		}
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, max)
		}
		c.Next()
	}
}

func Timeout(d time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), d)
		defer cancel()
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func IPRateLimit(l *ratelimit.Limiter) gin.HandlerFunc {
	if l == nil {
		return func(c *gin.Context) { c.Next() }
	}
	return func(c *gin.Context) {
		if ok, retryAfter := l.Allow(c.ClientIP()); !ok {
			response.Error(c, apperr.RateLimited(retryAfter))
			return
		}
		c.Next()
	}
}

type Authenticator interface {
	Authenticate(ctx context.Context, rawAccessToken string) (*dtoresponse.Principal, error)
}

func Authenticate(a Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw, ok := bearerToken(c.GetHeader("Authorization"))
		if !ok {
			response.Error(c, apperr.Unauthenticated())
			return
		}
		principal, err := a.Authenticate(c.Request.Context(), raw)
		if err != nil {
			response.Error(c, err)
			return
		}
		c.Set(principalContextKey, principal)
		c.Next()
	}
}

func RequireRoles(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := PrincipalFrom(c)
		if !ok {
			response.Error(c, apperr.Unauthenticated())
			return
		}
		if !slices.Contains(roles, principal.Role) {
			response.Error(c, apperr.Forbidden())
			return
		}
		c.Next()
	}
}

func PrincipalFrom(c *gin.Context) (*dtoresponse.Principal, bool) {
	v, ok := c.Get(principalContextKey)
	if !ok {
		return nil, false
	}
	principal, ok := v.(*dtoresponse.Principal)
	return principal, ok && principal != nil
}

func bearerToken(header string) (string, bool) {
	scheme, value, found := strings.Cut(header, " ")
	if !found || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}
	value = strings.TrimSpace(value)
	if value == "" || len(value) > maxBearerLength {
		return "", false
	}
	return value, true
}
