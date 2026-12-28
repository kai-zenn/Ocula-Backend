package config

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const PlaceholderJWTSecret = "replace_with_at_least_32_random_bytes"

const (
	EnvDevelopment = "development"
	EnvTest        = "test"
	EnvProduction  = "production"
)

const (
	minArgon2MemoryKiB  = 19456
	minArgon2Iterations = 2
)

type Config struct {
	AppEnv   string
	HTTPPort string

	DatabaseURL          string
	MigrationDatabaseURL string
	MigrationsPath       string
	DBMaxOpenConns       int
	DBMaxIdleConns       int
	DBConnMaxLifetime    time.Duration
	DBConnMaxIdleTime    time.Duration
	DBLogLevel           string

	JWTSecret       string
	JWTIssuer       string
	JWTAudience     string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration

	Argon2MemoryKiB   uint32
	Argon2Iterations  uint32
	Argon2Parallelism uint8

	RateLimitLoginPerMinute int
	RateLimitIPPerMinute    int

	TrustedProxies            []string
	MaxBodyBytes              int64
	RequestTimeout            time.Duration
	ShutdownTimeout           time.Duration
	MaterialUploadDir         string
	MaterialStorageDriver     string
	MaterialStorageBucket     string
	MaterialMaxUploadBytes    int64
	MaterialMaxAttachments    int
	MaterialTransferTimeout   time.Duration
	AWSEndpointURLS3          string
	AWSRegion                 string
	AWSAccessKeyID            string
	AWSSecretAccessKey        string
	DocumentConverterURL      string
	DocumentConverterUsername string
	DocumentConverterPassword string

	SeedTeacherPassword string
	SeedStudentPIN      string
}

func Load() (*Config, error) {
	v := viper.New()
	v.SetConfigFile(".env")
	v.SetConfigType("env")
	if err := v.ReadInConfig(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("config: read .env: %w", err)
	}
	v.AutomaticEnv()

	defaults := map[string]any{
		"APP_ENV":                     EnvDevelopment,
		"HTTP_PORT":                   "8080",
		"MIGRATIONS_PATH":             "file://migrations",
		"DB_MAX_OPEN_CONNS":           25,
		"DB_MAX_IDLE_CONNS":           10,
		"DB_CONN_MAX_LIFETIME":        "30m",
		"DB_CONN_MAX_IDLE_TIME":       "5m",
		"DB_LOG_LEVEL":                "warn",
		"JWT_ISSUER":                  "ocula-api",
		"JWT_AUDIENCE":                "ocula-mobile",
		"ACCESS_TOKEN_TTL":            "15m",
		"REFRESH_TOKEN_TTL":           "168h",
		"ARGON2_MEMORY_KIB":           19456,
		"ARGON2_ITERATIONS":           2,
		"ARGON2_PARALLELISM":          1,
		"RATE_LIMIT_LOGIN_PER_MINUTE": 5,
		"RATE_LIMIT_IP_PER_MINUTE":    30,
		"MAX_BODY_BYTES":              1 << 20,
		"REQUEST_TIMEOUT":             "15s",
		"SHUTDOWN_TIMEOUT":            "15s",
		"MATERIAL_UPLOAD_DIR":         "./uploads",
		"MATERIAL_STORAGE_DRIVER":     "local",
		"MATERIAL_MAX_UPLOAD_BYTES":   10 << 20,
		"MATERIAL_MAX_ATTACHMENTS":    10,
		"MATERIAL_TRANSFER_TIMEOUT":   "120s",
		"SEED_TEACHER_PASSWORD":       "demo-password-123",
		"SEED_STUDENT_PIN":            "123456",
	}
	for key, value := range defaults {
		v.SetDefault(key, value)
	}

	cfg := &Config{
		AppEnv:                    strings.ToLower(strings.TrimSpace(v.GetString("APP_ENV"))),
		HTTPPort:                  strings.TrimSpace(v.GetString("HTTP_PORT")),
		DatabaseURL:               strings.TrimSpace(v.GetString("DATABASE_URL")),
		MigrationDatabaseURL:      strings.TrimSpace(v.GetString("MIGRATION_DATABASE_URL")),
		MigrationsPath:            strings.TrimSpace(v.GetString("MIGRATIONS_PATH")),
		DBMaxOpenConns:            v.GetInt("DB_MAX_OPEN_CONNS"),
		DBMaxIdleConns:            v.GetInt("DB_MAX_IDLE_CONNS"),
		DBConnMaxLifetime:         v.GetDuration("DB_CONN_MAX_LIFETIME"),
		DBConnMaxIdleTime:         v.GetDuration("DB_CONN_MAX_IDLE_TIME"),
		DBLogLevel:                strings.ToLower(strings.TrimSpace(v.GetString("DB_LOG_LEVEL"))),
		JWTSecret:                 v.GetString("JWT_SECRET"),
		JWTIssuer:                 strings.TrimSpace(v.GetString("JWT_ISSUER")),
		JWTAudience:               strings.TrimSpace(v.GetString("JWT_AUDIENCE")),
		AccessTokenTTL:            v.GetDuration("ACCESS_TOKEN_TTL"),
		RefreshTokenTTL:           v.GetDuration("REFRESH_TOKEN_TTL"),
		Argon2MemoryKiB:           v.GetUint32("ARGON2_MEMORY_KIB"),
		Argon2Iterations:          v.GetUint32("ARGON2_ITERATIONS"),
		RateLimitLoginPerMinute:   v.GetInt("RATE_LIMIT_LOGIN_PER_MINUTE"),
		RateLimitIPPerMinute:      v.GetInt("RATE_LIMIT_IP_PER_MINUTE"),
		TrustedProxies:            splitList(v.GetString("TRUSTED_PROXIES")),
		MaxBodyBytes:              v.GetInt64("MAX_BODY_BYTES"),
		RequestTimeout:            v.GetDuration("REQUEST_TIMEOUT"),
		ShutdownTimeout:           v.GetDuration("SHUTDOWN_TIMEOUT"),
		SeedTeacherPassword:       v.GetString("SEED_TEACHER_PASSWORD"),
		SeedStudentPIN:            v.GetString("SEED_STUDENT_PIN"),
		MaterialUploadDir:         strings.TrimSpace(v.GetString("MATERIAL_UPLOAD_DIR")),
		MaterialStorageDriver:     strings.ToLower(strings.TrimSpace(v.GetString("MATERIAL_STORAGE_DRIVER"))),
		MaterialStorageBucket:     strings.TrimSpace(v.GetString("MATERIAL_STORAGE_BUCKET")),
		AWSEndpointURLS3:          strings.TrimSpace(v.GetString("AWS_ENDPOINT_URL_S3")),
		AWSRegion:                 strings.TrimSpace(v.GetString("AWS_REGION")),
		AWSAccessKeyID:            strings.TrimSpace(v.GetString("AWS_ACCESS_KEY_ID")),
		AWSSecretAccessKey:        strings.TrimSpace(v.GetString("AWS_SECRET_ACCESS_KEY")),
		DocumentConverterURL:      strings.TrimRight(strings.TrimSpace(v.GetString("DOCUMENT_CONVERTER_URL")), "/"),
		DocumentConverterUsername: strings.TrimSpace(v.GetString("DOCUMENT_CONVERTER_USERNAME")),
		DocumentConverterPassword: v.GetString("DOCUMENT_CONVERTER_PASSWORD"),
		MaterialMaxUploadBytes:    v.GetInt64("MATERIAL_MAX_UPLOAD_BYTES"),
		MaterialMaxAttachments:    v.GetInt("MATERIAL_MAX_ATTACHMENTS"),
		MaterialTransferTimeout:   v.GetDuration("MATERIAL_TRANSFER_TIMEOUT"),
	}
	if cfg.MigrationDatabaseURL == "" {
		cfg.MigrationDatabaseURL = cfg.DatabaseURL
	}

	parallelism := v.GetInt("ARGON2_PARALLELISM")
	if err := cfg.validate(parallelism); err != nil {
		return nil, err
	}
	cfg.Argon2Parallelism = uint8(parallelism)
	return cfg, nil
}

func (c *Config) IsProduction() bool { return c.AppEnv == EnvProduction }

func (c *Config) validate(parallelism int) error {
	var errs []error
	add := func(format string, args ...any) { errs = append(errs, fmt.Errorf(format, args...)) }

	switch c.AppEnv {
	case EnvDevelopment, EnvTest, EnvProduction:
	default:
		add("APP_ENV must be development, test or production (got %q)", c.AppEnv)
	}
	if c.DatabaseURL == "" {
		add("DATABASE_URL is required")
	}
	if len(c.JWTSecret) < 32 {
		add("JWT_SECRET must be at least 32 bytes")
	}
	if c.AppEnv != EnvDevelopment && c.AppEnv != EnvTest && c.JWTSecret == PlaceholderJWTSecret {
		add("JWT_SECRET is still the .env.example placeholder; generate a random secret")
	}
	if c.JWTIssuer == "" || c.JWTAudience == "" {
		add("JWT_ISSUER and JWT_AUDIENCE must not be empty")
	}
	if c.AccessTokenTTL <= 0 || c.RefreshTokenTTL <= 0 || c.RefreshTokenTTL <= c.AccessTokenTTL {
		add("ACCESS_TOKEN_TTL and REFRESH_TOKEN_TTL must be positive, and the refresh TTL must be longer")
	}
	if parallelism < 1 || parallelism > 255 {
		add("ARGON2_PARALLELISM must be between 1 and 255")
	}
	if c.Argon2MemoryKiB == 0 || c.Argon2Iterations == 0 {
		add("ARGON2_MEMORY_KIB and ARGON2_ITERATIONS must be positive")
	}
	if c.IsProduction() && (c.Argon2MemoryKiB < minArgon2MemoryKiB || c.Argon2Iterations < minArgon2Iterations) {
		add("production requires Argon2id of at least %d KiB memory and %d iterations", minArgon2MemoryKiB, minArgon2Iterations)
	}
	if c.RateLimitLoginPerMinute < 1 || c.RateLimitIPPerMinute < 1 {
		add("rate limits must be at least 1 per minute")
	}
	if c.MaxBodyBytes < 1 || c.RequestTimeout <= 0 || c.ShutdownTimeout <= 0 {
		add("MAX_BODY_BYTES, REQUEST_TIMEOUT and SHUTDOWN_TIMEOUT must be positive")
	}
	if c.DBMaxOpenConns < 1 || c.DBMaxIdleConns < 0 {
		add("DB_MAX_OPEN_CONNS must be >= 1 and DB_MAX_IDLE_CONNS >= 0")
	}
	switch c.MaterialStorageDriver {
	case "local":
	case "s3":
		if c.MaterialStorageBucket == "" {
			add("MATERIAL_STORAGE_BUCKET is required when MATERIAL_STORAGE_DRIVER=s3")
		}
		if c.AWSEndpointURLS3 == "" || c.AWSRegion == "" || c.AWSAccessKeyID == "" || c.AWSSecretAccessKey == "" {
			add("AWS_ENDPOINT_URL_S3, AWS_REGION, AWS_ACCESS_KEY_ID and AWS_SECRET_ACCESS_KEY are required when MATERIAL_STORAGE_DRIVER=s3")
		}
	default:
		add("MATERIAL_STORAGE_DRIVER must be local or s3 (got %q)", c.MaterialStorageDriver)
	}
	if c.DocumentConverterURL != "" {
		converterURL, err := url.ParseRequestURI(c.DocumentConverterURL)
		if err != nil || converterURL == nil || converterURL.Host == "" || (converterURL.Scheme != "https" && converterURL.Scheme != "http") || converterURL.User != nil || converterURL.RawQuery != "" || converterURL.Fragment != "" {
			add("DOCUMENT_CONVERTER_URL must be an absolute HTTP(S) URL without credentials, query or fragment")
		}
		if c.DocumentConverterUsername == "" || c.DocumentConverterPassword == "" {
			add("DOCUMENT_CONVERTER_USERNAME and DOCUMENT_CONVERTER_PASSWORD are required when DOCUMENT_CONVERTER_URL is set")
		}
	} else if c.DocumentConverterUsername != "" || c.DocumentConverterPassword != "" {
		add("DOCUMENT_CONVERTER_URL is required when converter credentials are set")
	}
	if c.MaterialUploadDir == "" || c.MaterialMaxUploadBytes < 1 || c.MaterialMaxAttachments < 1 || c.MaterialTransferTimeout <= 0 {
		add("MATERIAL_UPLOAD_DIR, MATERIAL_MAX_UPLOAD_BYTES, MATERIAL_MAX_ATTACHMENTS and MATERIAL_TRANSFER_TIMEOUT must be valid")
	}
	if c.HTTPPort == "" {
		add("HTTP_PORT must not be empty")
	}
	return errors.Join(errs...)
}

func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
