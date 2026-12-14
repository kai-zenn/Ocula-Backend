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
	IPLimiter *ratelimit.Limiter

	// Usecases per Module
	Auth          usecase.IAuthUsecase
	LearningSpace usecase.ILearningSpaceUsecase
	Enrollment    usecase.IEnrollmentUsecase
}

// routeHandlers membungkus semua HTTP handler agar parameter fungsi register* tidak membengkak.
type routeHandlers struct {
	health        *handler.HealthHandler
	auth          *handler.AuthHandler
	learningSpace *handler.LearningSpaceHandler
	enrollment    *handler.EnrollmentHandler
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

	// Inisialisasi seluruh handler di satu tempat
	h := routeHandlers{
		health:        handler.NewHealthHandler(d.Pinger),
		auth:          handler.NewAuthHandler(d.Auth),
		learningSpace: handler.NewLearningSpaceHandler(d.LearningSpace),
		enrollment:    handler.NewEnrollmentHandler(d.Enrollment),
	}

	// Root health endpoints
	r.GET("/healthz", h.health.Healthz)
	r.GET("/readyz", h.health.Readyz)

	v1 := r.Group("/api/v1")
	v1.GET("/healthz", h.health.Healthz)
	v1.GET("/readyz", h.health.Readyz)

	ipLimit := middleware.IPRateLimit(d.IPLimiter)
	
	// Mount endpoint per domain/role
	registerAuthRoutes(v1, h, d.Auth, ipLimit)

	registerTeacherRoutes(v1.Group("/teacher",
		middleware.Authenticate(d.Auth),
		middleware.RequireRoles(entity.RoleTeacher),
	), h)

	registerStudentRoutes(v1.Group("/student",
		middleware.Authenticate(d.Auth),
		middleware.RequireRoles(entity.RoleStudent),
	), h, ipLimit)

	return r
}

// AUTH ROUTES (/api/v1/auth)
func registerAuthRoutes(v1 *gin.RouterGroup, h routeHandlers, authUC usecase.IAuthUsecase, ipLimit gin.HandlerFunc) {
	authGroup := v1.Group("/auth")

	authGroup.POST("/teacher/login", ipLimit, h.auth.TeacherLogin)
	authGroup.POST("/student/login", ipLimit, h.auth.StudentLogin)
	authGroup.POST("/teacher/register", ipLimit, h.auth.TeacherRegister)
	authGroup.POST("/student/register", ipLimit, h.auth.StudentRegister)
	authGroup.POST("/refresh", ipLimit, h.auth.Refresh)
	authGroup.POST("/logout", h.auth.Logout)
	authGroup.GET("/me", middleware.Authenticate(authUC), h.auth.Me)
}

// TEACHER ROUTES (/api/v1/teacher)
func registerTeacherRoutes(g *gin.RouterGroup, h routeHandlers) {
	// Module Learning Space 
	spaces := g.Group("/learning-spaces")
	{
		spaces.POST("", h.learningSpace.Create)
		spaces.GET("", h.learningSpace.ListMine)
		spaces.GET("/:id", h.learningSpace.GetByID)
		spaces.PATCH("/:id", h.learningSpace.Update)

		// Join Codes
		spaces.POST("/:id/join-codes", h.learningSpace.CreateJoinCode)
		spaces.GET("/:id/join-codes", h.learningSpace.ListJoinCodes)
		spaces.DELETE("/:id/join-codes/:codeId", h.learningSpace.RevokeJoinCode)
	}

	// Module Enrollment  
	enrollments := g.Group("/enrollments")
	{
		enrollments.POST("/:enrollmentId/remove", h.enrollment.Remove)
	}
	// Module Subject, Topic, Material  
	// Module Quiz  
}

// STUDENT ROUTES (/api/v1/student)
func registerStudentRoutes(g *gin.RouterGroup, h routeHandlers, ipLimit gin.HandlerFunc) {
	// Module Learning Space
	spaces := g.Group("/learning-spaces")
	{
		spaces.GET("", h.learningSpace.ListMine)
	}

	// Module Enrollment
	enrollments := g.Group("/enrollments")
	{
		enrollments.POST("", ipLimit, h.enrollment.Join)
		enrollments.GET("", h.enrollment.ListMine)
		enrollments.POST("/:enrollmentId/leave", h.enrollment.Leave)
	}
	// Module Learning Content & Progress  
	// Module Quiz Attempt  
	// Module Accessibility & Calibration  
}

type Rest struct {
	deps Deps
}

func NewRest(deps Deps) *Rest {
	return &Rest{deps: deps}
}

func (r *Rest) MountEndPoint() *gin.Engine {
	return New(r.deps)
}
