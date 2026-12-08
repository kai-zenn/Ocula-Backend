package config

import (
	"strings"
	"testing"
)

const goodSecret = "0123456789abcdef0123456789abcdef"

func setEnv(t *testing.T, overrides map[string]string) {
	t.Helper()
	clearEnv(t)
	base := map[string]string{
		"APP_ENV":      "development",
		"DATABASE_URL": "postgres://u:p@localhost:5432/db?sslmode=disable",
		"JWT_SECRET":   goodSecret,
	}
	for k, v := range overrides {
		base[k] = v
	}
	for k, v := range base {
		t.Setenv(k, v)
	}
}

func TestLoadDefaults(t *testing.T) {
	t.Chdir(t.TempDir())
	setEnv(t, nil)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPPort != "8080" || cfg.JWTIssuer != "ocula-api" || cfg.JWTAudience != "ocula-mobile" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.AccessTokenTTL.Minutes() != 15 || cfg.RefreshTokenTTL.Hours() != 168 {
		t.Fatalf("unexpected TTL defaults: %v / %v", cfg.AccessTokenTTL, cfg.RefreshTokenTTL)
	}
	if cfg.Argon2MemoryKiB != 19456 || cfg.Argon2Iterations != 2 || cfg.Argon2Parallelism != 1 {
		t.Fatalf("unexpected Argon2 defaults: %+v", cfg)
	}
	if cfg.MigrationDatabaseURL != cfg.DatabaseURL {
		t.Fatal("MigrationDatabaseURL should default to DatabaseURL")
	}
}

func TestEnvironmentOverridesDotEnvFile(t *testing.T) {
	clearEnv(t)
	t.Chdir(t.TempDir())
	writeFile(t, ".env", "HTTP_PORT=9999\nDATABASE_URL=postgres://file/db\nJWT_SECRET="+goodSecret+"\n")
	t.Setenv("HTTP_PORT", "7777")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.HTTPPort != "7777" {
		t.Fatalf("HTTPPort = %q, want the environment value 7777", cfg.HTTPPort)
	}
	if cfg.DatabaseURL != "postgres://file/db" {
		t.Fatalf("DatabaseURL = %q, want the .env value", cfg.DatabaseURL)
	}
}

func TestValidationFailures(t *testing.T) {
	cases := map[string]struct {
		env  map[string]string
		want string
	}{
		"missing database url":        {map[string]string{"DATABASE_URL": ""}, "DATABASE_URL"},
		"short secret":                {map[string]string{"JWT_SECRET": "short"}, "JWT_SECRET"},
		"placeholder secret in prod":  {map[string]string{"APP_ENV": "production", "JWT_SECRET": PlaceholderJWTSecret}, "placeholder"},
		"weak argon2 in prod":         {map[string]string{"APP_ENV": "production", "ARGON2_MEMORY_KIB": "64"}, "Argon2id"},
		"unknown env":                 {map[string]string{"APP_ENV": "staging"}, "APP_ENV"},
		"refresh shorter than access": {map[string]string{"ACCESS_TOKEN_TTL": "2h", "REFRESH_TOKEN_TTL": "1h"}, "TTL"},
		"zero rate limit":             {map[string]string{"RATE_LIMIT_LOGIN_PER_MINUTE": "0"}, "rate limits"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Chdir(t.TempDir())
			setEnv(t, tc.env)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("Load error = %v, want it to mention %q", err, tc.want)
			}
		})
	}
}

func TestPlaceholderSecretAllowedInDevelopment(t *testing.T) {
	t.Chdir(t.TempDir())
	setEnv(t, map[string]string{"JWT_SECRET": PlaceholderJWTSecret})
	if _, err := Load(); err != nil {
		t.Fatalf("placeholder should be accepted in development: %v", err)
	}
}

func TestSplitList(t *testing.T) {
	got := splitList(" 10.0.0.0/8 , ,127.0.0.1,")
	if len(got) != 2 || got[0] != "10.0.0.0/8" || got[1] != "127.0.0.1" {
		t.Fatalf("splitList = %v", got)
	}
	if splitList("") != nil {
		t.Fatal("empty input should yield nil")
	}
}
