package database_test

import (
	"context"
	"os"
	"testing"
	"time"

	"ocula-backend/internal/pkgs/database"
)

func TestMigrationsUpDownUp(t *testing.T) {
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	source := "file://../../../migrations"

	if err := database.MigrateUp(source, dbURL); err != nil {
		t.Fatalf("up: %v", err)
	}
	if err := database.MigrateUp(source, dbURL); err != nil {
		t.Fatalf("second up must be a no-op: %v", err)
	}
	version, dirty, err := database.MigrateVersion(source, dbURL)
	if err != nil || dirty || version < 1 {
		t.Fatalf("version = %d dirty=%v err=%v", version, dirty, err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	db, err := database.Open(ctx, database.Options{URL: dbURL, MaxOpenConns: 2, MaxIdleConns: 1})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	sqlDB, _ := db.DB()
	defer sqlDB.Close()

	for _, table := range []string{"accounts", "learning_spaces", "space_join_codes", "enrollments", "subjects", "topics", "materials", "quizzes", "quiz_versions", "quiz_questions", "quiz_options", "material_progress", "quiz_attempts", "quiz_attempt_answers", "learner_accessibility_settings", "devices", "calibration_sessions", "consent_records", "auth_sessions"} {
		var exists bool
		if err := db.WithContext(ctx).Raw("SELECT to_regclass(?) IS NOT NULL", "public."+table).Scan(&exists).Error; err != nil || !exists {
			t.Fatalf("table %s missing after up (err=%v)", table, err)
		}
	}
	for _, table := range []string{"organizations", "organization_memberships"} {
		var exists bool
		if err := db.WithContext(ctx).Raw("SELECT to_regclass(?) IS NOT NULL", "public."+table).Scan(&exists).Error; err != nil || exists {
			t.Fatalf("table %s should not exist after up (exists=%v err=%v)", table, exists, err)
		}
	}
	for _, table := range []string{"users", "student_profiles", "student_codes"} {
		var exists bool
		if err := db.WithContext(ctx).Raw("SELECT to_regclass(?) IS NOT NULL", "public."+table).Scan(&exists).Error; err != nil || exists {
			t.Fatalf("legacy table %s should not exist after up (exists=%v err=%v)", table, exists, err)
		}
	}
	var accountIDNullable string
	if err := db.WithContext(ctx).Raw(`
		SELECT is_nullable FROM information_schema.columns
		WHERE table_schema = 'public' AND table_name = 'auth_sessions' AND column_name = 'account_id'
	`).Scan(&accountIDNullable).Error; err != nil || accountIDNullable != "NO" {
		t.Fatalf("auth_sessions.account_id nullable = %q (err=%v), want NO", accountIDNullable, err)
	}

	if err := database.MigrateDown(source, dbURL, int(version)); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := database.MigrateUp(source, dbURL); err != nil {
		t.Fatalf("up after down: %v", err)
	}
}
