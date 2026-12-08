package config

import (
	"os"
	"testing"
)

var knownKeys = []string{
	"APP_ENV", "HTTP_PORT", "DATABASE_URL", "MIGRATION_DATABASE_URL", "MIGRATIONS_PATH",
	"DB_MAX_OPEN_CONNS", "DB_MAX_IDLE_CONNS", "DB_CONN_MAX_LIFETIME", "DB_CONN_MAX_IDLE_TIME", "DB_LOG_LEVEL",
	"JWT_SECRET", "JWT_ISSUER", "JWT_AUDIENCE", "ACCESS_TOKEN_TTL", "REFRESH_TOKEN_TTL",
	"ARGON2_MEMORY_KIB", "ARGON2_ITERATIONS", "ARGON2_PARALLELISM",
	"RATE_LIMIT_LOGIN_PER_MINUTE", "RATE_LIMIT_IP_PER_MINUTE",
	"TRUSTED_PROXIES", "MAX_BODY_BYTES", "REQUEST_TIMEOUT", "SHUTDOWN_TIMEOUT",
	"SEED_TEACHER_PASSWORD", "SEED_STUDENT_PIN",
}

func clearEnv(t *testing.T) {
	t.Helper()
	for _, key := range knownKeys {
		t.Setenv(key, "")
	}
}

func writeFile(t *testing.T, name, content string) {
	t.Helper()
	if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
