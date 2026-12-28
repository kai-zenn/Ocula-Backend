package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"gorm.io/gorm"

	"ocula-backend/internal/config"
	deliveryhttp "ocula-backend/internal/delivery/http"
	"ocula-backend/internal/pkgs/database"
	"ocula-backend/internal/pkgs/documentconverter"
	filestorage "ocula-backend/internal/pkgs/filestorage"
	"ocula-backend/internal/pkgs/password"
	"ocula-backend/internal/pkgs/ratelimit"
	"ocula-backend/internal/pkgs/token"
	postgresrepo "ocula-backend/internal/repository/postgres"
	"ocula-backend/internal/seed"
	"ocula-backend/internal/usecase"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	command := "serve"
	if len(args) > 0 {
		command = args[0]
	}

	if command == "healthcheck" {
		return healthcheck()
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	setupLogger(cfg)

	switch command {
	case "serve":
		return serve(cfg)
	case "migrate":
		return migrateCommand(cfg, args[1:])
	case "seed":
		return seedCommand(cfg)
	default:
		return fmt.Errorf("unknown command %q (use serve, migrate, seed or healthcheck)", command)
	}
}

func setupLogger(cfg *config.Config) {
	var handler slog.Handler
	if cfg.IsProduction() {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(handler))
}

func openDB(ctx context.Context, cfg *config.Config) (*gorm.DB, error) {
	return database.Open(ctx, database.Options{
		URL:             cfg.DatabaseURL,
		MaxOpenConns:    cfg.DBMaxOpenConns,
		MaxIdleConns:    cfg.DBMaxIdleConns,
		ConnMaxLifetime: cfg.DBConnMaxLifetime,
		ConnMaxIdleTime: cfg.DBConnMaxIdleTime,
		LogLevel:        database.ParseLogLevel(cfg.DBLogLevel, cfg.IsProduction()),
		ConnectAttempts: 10,
		ConnectDelay:    2 * time.Second,
	})
}

func newHasher(cfg *config.Config) (*password.Hasher, error) {
	return password.NewHasher(password.Params{
		MemoryKiB:   cfg.Argon2MemoryKiB,
		Iterations:  cfg.Argon2Iterations,
		Parallelism: cfg.Argon2Parallelism,
	})
}

func newMaterialFileStorage(cfg *config.Config) (filestorage.IFileStorage, error) {
	switch cfg.MaterialStorageDriver {
	case "local":
		return filestorage.NewLocalFileStorage(cfg.MaterialUploadDir, cfg.MaterialMaxUploadBytes), nil
	case "s3":
		return filestorage.NewS3FileStorage(filestorage.S3Config{
			Endpoint:        cfg.AWSEndpointURLS3,
			Region:          cfg.AWSRegion,
			Bucket:          cfg.MaterialStorageBucket,
			AccessKeyID:     cfg.AWSAccessKeyID,
			SecretAccessKey: cfg.AWSSecretAccessKey,
			MaxBytes:        cfg.MaterialMaxUploadBytes,
		})
	default:
		return nil, fmt.Errorf("unsupported material storage driver %q", cfg.MaterialStorageDriver)
	}
}

func serve(cfg *config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}

	hasher, err := newHasher(cfg)
	if err != nil {
		return err
	}
	tokens, err := token.NewManager(token.Config{
		Secret:    []byte(cfg.JWTSecret),
		Issuer:    cfg.JWTIssuer,
		Audience:  cfg.JWTAudience,
		AccessTTL: cfg.AccessTokenTTL,
	})
	if err != nil {
		return err
	}

	txManager := postgresrepo.NewTxManager(db)

	// Repositories
	accountRepo := postgresrepo.NewAccountRepository(db)
	sessionRepo := postgresrepo.NewSessionRepository(db)
	learningSpaceRepo := postgresrepo.NewLearningSpaceRepository(db)
	joinCodeRepo := postgresrepo.NewSpaceJoinCodeRepository(db)
	enrollmentRepo := postgresrepo.NewEnrollmentRepository(db)
	subjectRepo := postgresrepo.NewSubjectRepository(db)
	topicRepo := postgresrepo.NewTopicRepository(db)
	materialRepo := postgresrepo.NewMaterialRepository(db)
	progressRepo := postgresrepo.NewMaterialProgressRepository(db)
	quizRepo := postgresrepo.NewQuizRepository(db)
	quizVersionRepo := postgresrepo.NewQuizVersionRepository(db)
	quizQuestionRepo := postgresrepo.NewQuizQuestionRepository(db)
	quizOptionRepo := postgresrepo.NewQuizOptionRepository(db)
	quizAttemptRepo := postgresrepo.NewQuizAttemptRepository(db)
	attachmentRepo := postgresrepo.NewMaterialAttachmentRepository(db)
	fileStorage, err := newMaterialFileStorage(cfg)
	if err != nil {
		return fmt.Errorf("initialize material file storage: %w", err)
	}

	// Usecases
	authUsecase := usecase.NewAuthUsecase(
		accountRepo,
		sessionRepo,
		txManager,
		hasher,
		tokens,
		usecase.NewLoginGuard(cfg.RateLimitLoginPerMinute),
		cfg.AccessTokenTTL,
		cfg.RefreshTokenTTL,
	)
	learningSpaceUsecase := usecase.NewLearningSpaceUsecase(
		learningSpaceRepo,
		joinCodeRepo,
	)
	enrollmentUsecase := usecase.NewEnrollmentUsecase(txManager, learningSpaceRepo, enrollmentRepo)
	contentUsecase := usecase.NewContentUsecase(
		learningSpaceRepo,
		enrollmentRepo,
		subjectRepo,
		topicRepo,
		materialRepo,
	)
	progressUsecase := usecase.NewProgressUsecase(
		learningSpaceRepo,
		enrollmentRepo,
		subjectRepo,
		topicRepo,
		materialRepo,
		progressRepo,
		accountRepo,
		quizAttemptRepo,
		quizOptionRepo,
	)
	quizUsecase := usecase.NewQuizUsecase(
		txManager,
		learningSpaceRepo,
		enrollmentRepo,
		subjectRepo,
		topicRepo,
		quizRepo,
		quizVersionRepo,
		quizQuestionRepo,
		quizOptionRepo,
		quizAttemptRepo,
	)

	var documentConverter usecase.DocumentConverter
	if cfg.DocumentConverterURL != "" {
		documentConverter = documentconverter.NewGotenbergClient(
			cfg.DocumentConverterURL,
			cfg.DocumentConverterUsername,
			cfg.DocumentConverterPassword,
			cfg.MaterialTransferTimeout,
		)
	} else {
		slog.Warn("DOCUMENT_CONVERTER_URL belum dikonfigurasi; upload DOCX/PPTX tidak akan menghasilkan PDF pratinjau")
	}
	attachmentUsecase := usecase.NewAttachmentUsecase(
		attachmentRepo,
		materialRepo,
		topicRepo,
		subjectRepo,
		learningSpaceRepo,
		enrollmentRepo,
		fileStorage,
		cfg.MaterialMaxUploadBytes,
		cfg.MaterialMaxAttachments,
		documentConverter,
	)

	// HTTP Server
	engine := deliveryhttp.NewRest(deliveryhttp.Deps{
		Options: deliveryhttp.Options{
			Production:              cfg.IsProduction(),
			TrustedProxies:          cfg.TrustedProxies,
			MaxBodyBytes:            cfg.MaxBodyBytes,
			RequestTimeout:          cfg.RequestTimeout,
			MaterialUploadMaxBytes:  cfg.MaterialMaxUploadBytes,
			MaterialTransferTimeout: cfg.MaterialTransferTimeout,
		},
		Pinger:        postgresrepo.NewPinger(db),
		IPLimiter:     ratelimit.NewLimiter(cfg.RateLimitIPPerMinute, time.Minute),
		Auth:          authUsecase,
		LearningSpace: learningSpaceUsecase,
		Enrollment:    enrollmentUsecase,
		Content:       contentUsecase,
		Progress:      progressUsecase,
		Quiz:          quizUsecase,
		Attachment:    attachmentUsecase,
	}).MountEndPoint()

	srv := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serveErr := make(chan error, 1)
	go func() {
		slog.Info("api listening", "addr", srv.Addr, "env", cfg.AppEnv)
		serveErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serveErr:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("http server: %w", err)
		}
		return nil
	case <-ctx.Done():
		slog.Info("shutting down")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("graceful shutdown: %w", err)
	}
	slog.Info("stopped")
	return nil
}

func migrateCommand(cfg *config.Config, args []string) error {
	if len(args) == 0 {
		return errors.New("usage: api migrate up | down [steps] | version")
	}

	switch args[0] {
	case "up":
		if err := database.MigrateUp(cfg.MigrationsPath, cfg.MigrationDatabaseURL); err != nil {
			return err
		}
		slog.Info("migrations applied")
		return nil

	case "down":
		steps := 1
		if len(args) > 1 {
			n, err := strconv.Atoi(args[1])
			if err != nil || n < 1 {
				return fmt.Errorf("invalid step count %q", args[1])
			}
			steps = n
		}
		if err := database.MigrateDown(cfg.MigrationsPath, cfg.MigrationDatabaseURL, steps); err != nil {
			return err
		}
		slog.Info("migrations rolled back", "steps", steps)
		return nil

	case "version":
		version, dirty, err := database.MigrateVersion(cfg.MigrationsPath, cfg.MigrationDatabaseURL)
		if err != nil {
			return err
		}
		fmt.Printf("version=%d dirty=%t\n", version, dirty)
		return nil

	default:
		return fmt.Errorf("unknown migrate command %q (use up, down or version)", args[0])
	}
}

func seedCommand(cfg *config.Config) error {
	if cfg.IsProduction() {
		return errors.New("seed refuses to run when APP_ENV=production")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()

	db, err := openDB(ctx, cfg)
	if err != nil {
		return err
	}
	if sqlDB, err := db.DB(); err == nil {
		defer sqlDB.Close()
	}
	hasher, err := newHasher(cfg)
	if err != nil {
		return err
	}

	if err := seed.Run(ctx, postgresrepo.NewTxManager(db), hasher, seed.Options{
		TeacherPassword: cfg.SeedTeacherPassword,
		StudentPIN:      cfg.SeedStudentPIN,
	}); err != nil {
		return err
	}
	slog.Info("seed complete")
	return nil
}

func healthcheck() error {
	port := os.Getenv("HTTP_PORT")
	if port == "" {
		port = "8080"
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Get("http://127.0.0.1:" + port + "/healthz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned status %d", resp.StatusCode)
	}
	return nil
}
