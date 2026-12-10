package router

import (
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"ocula-backend/internal/delivery/http/handler"
	"ocula-backend/internal/delivery/http/middleware"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/ratelimit"
	"ocula-backend/internal/pkgs/response"
	"ocula-backend/internal/repository"
	"ocula-backend/internal/usecase"
)

type Options struct {
	Production     bool
	TrustedProxies []string
	MaxBodyBytes   int64
	RequestTimeout time.Duration
}

type Deps struct {
	Options   Options
	Pinger    repository.Pinger
	Auth      usecase.IAuthUsecase
	IPLimiter *ratelimit.Limiter
}

var registerValidatorOnce sync.Once

func useJSONFieldNames() {
	registerValidatorOnce.Do(func() {
		v, ok := binding.Validator.Engine().(*validator.Validate)
		if !ok {
			return
		}
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
			if name == "" || name == "-" {
				return f.Name
			}
			return name
		})
		_ = v.RegisterValidation("notblank", func(fl validator.FieldLevel) bool {
			return strings.TrimSpace(fl.Field().String()) != ""
		})
	})
}

func New(d Deps) *gin.Engine {
	useJSONFieldNames()
	if d.Options.Production {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	if len(d.Options.TrustedProxies) > 0 {
		_ = r.SetTrustedProxies(d.Options.TrustedProxies)
	} else {
		_ = r.SetTrustedProxies(nil)
	}
	r.RedirectTrailingSlash = false

	r.Use(
		middleware.RequestID(),
		middleware.Logger(),
		middleware.Recovery(),
		middleware.SecurityHeaders(),
		middleware.BodyLimit(d.Options.MaxBodyBytes),
		middleware.Timeout(d.Options.RequestTimeout),
	)

	r.NoRoute(func(c *gin.Context) { response.Error(c, apperr.NotFound()) })
	r.NoMethod(func(c *gin.Context) { response.Error(c, apperr.NotFound()) })

	health := handler.NewHealthHandler(d.Pinger)
	authHandler := handler.NewAuthHandler(d.Auth)

	r.GET("/healthz", health.Healthz)
	r.GET("/readyz", health.Readyz)

	v1 := r.Group("/api/v1")
	v1.GET("/healthz", health.Healthz)
	v1.GET("/readyz", health.Readyz)

	authGroup := v1.Group("/auth")
	ipLimit := middleware.IPRateLimit(d.IPLimiter)
	authGroup.POST("/teacher/login", ipLimit, authHandler.TeacherLogin)
	authGroup.POST("/student/login", ipLimit, authHandler.StudentLogin)
	authGroup.POST("/teacher/register", ipLimit, authHandler.TeacherRegister)
	authGroup.POST("/student/register", ipLimit, authHandler.StudentRegister)
	authGroup.POST("/refresh", ipLimit, authHandler.Refresh)
	authGroup.POST("/logout", authHandler.Logout)
	authGroup.GET("/me", middleware.Authenticate(d.Auth), authHandler.Me)

	registerTeacherRoutes(v1.Group("/teacher",
		middleware.Authenticate(d.Auth),
		middleware.RequireRoles(entity.RoleTeacher),
	))
	registerStudentRoutes(v1.Group("/student",
		middleware.Authenticate(d.Auth),
		middleware.RequireRoles(entity.RoleStudent),
	))

	return r
}

func registerTeacherRoutes(_ *gin.RouterGroup) {}

func registerStudentRoutes(_ *gin.RouterGroup) {}

type Rest struct {
	deps Deps
}

func NewRest(deps Deps) *Rest {
	return &Rest{deps: deps}
}

func (r *Rest) MountEndPoint() *gin.Engine {
	return New(r.deps)
}
