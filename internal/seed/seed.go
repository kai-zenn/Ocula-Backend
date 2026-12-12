package seed

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/password"
	"ocula-backend/internal/repository"
)

const (
	DemoTeacherEmail = "teacher@example.test"
	DemoTeacherName  = "Demo Teacher"
)

var namespace = uuid.MustParse("6f1c1f0e-3f6e-4f0e-9a52-5e0c1d9b7a10")

func id(name string) uuid.UUID { return uuid.NewSHA1(namespace, []byte(name)) }

type demoStudent struct {
	Code       string
	Name       string
	GradeLabel string
	AvatarID   string
}

var demoStudents = []demoStudent{
	{Code: "STU-0001", Name: "Student One", GradeLabel: "Kelas 4", AvatarID: "avatar_fox_01"},
	{Code: "STU-0002", Name: "Student Two", GradeLabel: "Kelas 4", AvatarID: "avatar_owl_01"},
}

type Options struct {
	TeacherPassword string
	StudentPIN      string
	Now             func() time.Time
	Logger          *slog.Logger
}

func Run(ctx context.Context, store repository.TxManager, hasher *password.Hasher, opts Options) error {
	if opts.TeacherPassword == "" || opts.StudentPIN == "" {
		return errors.New("seed: teacher password and student PIN are required")
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	log := opts.Logger
	if log == nil {
		log = slog.Default()
	}

	return store.WithinTx(ctx, func(r repository.RepoSet) error {
		ts := now().UTC()

		if err := ensureTeacher(ctx, r, hasher, opts.TeacherPassword, ts, log); err != nil {
			return err
		}
		for _, s := range demoStudents {
			if err := ensureStudent(ctx, r, hasher, opts.StudentPIN, s, ts, log); err != nil {
				return err
			}
		}
		return nil
	})
}

func ensureTeacher(ctx context.Context, r repository.RepoSet, hasher *password.Hasher, secret string,
	ts time.Time, log *slog.Logger) error {

	_, err := r.Accounts.FindByEmail(ctx, DemoTeacherEmail)
	if errors.Is(err, repository.ErrNotFound) {
		hash, err := hasher.Hash(secret)
		if err != nil {
			return err
		}
		email := DemoTeacherEmail
		account := &entity.Account{
			ID:           id("account:teacher"),
			DisplayName:  DemoTeacherName,
			Email:        &email,
			PasswordHash: &hash,
			Role:         entity.RoleTeacher,
			Status:       entity.AccountStatusActive,
			CreatedAt:    ts,
			UpdatedAt:    ts,
		}
		if err := r.Accounts.Create(ctx, account); err != nil {
			return fmt.Errorf("seed: create teacher: %w", err)
		}
		log.Info("seeded teacher", "email", DemoTeacherEmail)
	} else if err != nil {
		return err
	}
	return nil
}

func ensureStudent(ctx context.Context, r repository.RepoSet, hasher *password.Hasher, pin string,
	s demoStudent, ts time.Time, log *slog.Logger) error {

	_, err := r.Accounts.FindByStudentCode(ctx, s.Code)
	if err == nil {
		return nil
	}
	if !errors.Is(err, repository.ErrNotFound) {
		return err
	}

	pinHash, err := hasher.Hash(pin)
	if err != nil {
		return err
	}
	code := s.Code
	account := &entity.Account{
		ID:          id("account:student:" + s.Code),
		DisplayName: s.Name,
		Role:        entity.RoleStudent,
		StudentCode: &code,
		PINHash:     &pinHash,
		Status:      entity.AccountStatusActive,
		CreatedAt:   ts,
		UpdatedAt:   ts,
	}
	if err := r.Accounts.Create(ctx, account); err != nil {
		return fmt.Errorf("seed: create student %s: %w", s.Code, err)
	}
	log.Info("seeded student", "student_code", s.Code)
	return nil
}

func ptr(value string) *string { return &value }
