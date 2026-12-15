package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"

	"ocula-backend/internal/dto/request"
	"ocula-backend/internal/dto/response"
	"ocula-backend/internal/entity"
	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/token"
	"ocula-backend/internal/repository"
)

// PasswordInterface mendefinisikan kontrak hashing dan verifikasi kata sandi/PIN.
type PasswordInterface interface {
	Hash(plain string) (string, error)
	Verify(plain, encoded string) (bool, error)
	DummyVerify(plain string)
}

// JWTInterface mendefinisikan kontrak penerbitan dan pembacaan access token JWT.
type JWTInterface interface {
	IssueAccessToken(userID, sessionID uuid.UUID, role string) (string, time.Time, error)
	ParseAccessToken(raw string) (*token.Claims, error)
}

// IAuthUsecase mendefinisikan operasi bisnis autentikasi guru dan siswa.
type IAuthUsecase interface {
	TeacherLogin(ctx context.Context, in request.TeacherLoginRequest) (*response.AuthResult, error)
	StudentLogin(ctx context.Context, in request.StudentLoginRequest) (*response.AuthResult, error)
	TeacherRegister(ctx context.Context, req request.RegisterTeacherRequest) (*response.AuthResult, error)
	StudentRegister(ctx context.Context, req request.RegisterStudentRequest) (*response.AuthResult, error)
	Refresh(ctx context.Context, rawToken string) (*response.AuthResult, error)
	Logout(ctx context.Context, rawToken string) error
	Authenticate(ctx context.Context, rawAccessToken string) (*response.Principal, error)
	Me(ctx context.Context, p *response.Principal) (*response.MeResult, error)
}

// AuthUsecase mengorkestrasi registrasi, login, rotasi sesi, dan validasi token.
type AuthUsecase struct {
	accountRepo repository.IAccountRepository
	txManager   repository.TxManager
	hasher      PasswordInterface
	tokens      JWTInterface
	guard       *LoginGuard
	accessTTL   time.Duration
	refreshTTL  time.Duration
	now         func() time.Time

	sessionRepo repository.ISessionRepository
}

// NewAuthUsecase membuat instance AuthUsecase beserta dependensi repositori dan keamanannya.
func NewAuthUsecase(
	accountRepo repository.IAccountRepository,
	sessionRepo repository.ISessionRepository,
	txManager repository.TxManager,
	hasher PasswordInterface,
	tokens JWTInterface,
	guard *LoginGuard,
	accessTTL time.Duration,
	refreshTTL time.Duration,
	now ...func() time.Time,
) IAuthUsecase {
	clock := time.Now
	if len(now) > 0 && now[0] != nil {
		clock = now[0]
	}
	return &AuthUsecase{
		accountRepo: accountRepo,
		sessionRepo: sessionRepo,
		txManager:   txManager,
		hasher:      hasher,
		tokens:      tokens,
		guard:       guard,
		accessTTL:   accessTTL,
		refreshTTL:  refreshTTL,
		now:         func() time.Time { return clock().UTC() },
	}
}

var _ IAuthUsecase = (*AuthUsecase)(nil)

// TeacherLogin memverifikasi kredensial email dan password guru serta menerbitkan sesi baru.
func (u *AuthUsecase) TeacherLogin(ctx context.Context, in request.TeacherLoginRequest) (*response.AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	key := "teacher|" + email

	if err := u.guard.Check(key); err != nil {
		return nil, err
	}

	account, err := u.accountRepo.FindByEmail(ctx, email)
	if err != nil {
		return u.loginLookupError(key, in.Password, err)
	}
	if account.Role != entity.RoleTeacher || account.PasswordHash == nil {
		return u.loginLookupError(key, in.Password, repository.ErrNotFound)
	}

	return u.login(ctx, key, in.Password, account)
}

// StudentLogin memverifikasi kode siswa dan PIN serta menerbitkan sesi baru.
func (u *AuthUsecase) StudentLogin(ctx context.Context, in request.StudentLoginRequest) (*response.AuthResult, error) {
	code := strings.ToUpper(strings.TrimSpace(in.StudentCode))
	key := "student|" + strings.ToLower(code)

	if err := u.guard.Check(key); err != nil {
		return nil, err
	}

	account, err := u.accountRepo.FindByStudentCode(ctx, code)
	if err != nil {
		return u.loginLookupError(key, in.PIN, err)
	}
	if account.Role != entity.RoleStudent || account.PINHash == nil {
		return u.loginLookupError(key, in.PIN, repository.ErrNotFound)
	}

	return u.login(ctx, key, in.PIN, account)
}

// TeacherRegister mendaftarkan akun guru baru dan langsung membuat sesi login awal.
func (u *AuthUsecase) TeacherRegister(ctx context.Context, req request.RegisterTeacherRequest) (*response.AuthResult, error) {
	displayName := strings.TrimSpace(req.DisplayName)
	email := strings.ToLower(strings.TrimSpace(req.Email))

	if displayName == "" {
		return nil, apperr.BadRequest("nama lengkap tidak boleh kosong")
	}
	if len(req.Password) < 8 {
		return nil, apperr.BadRequest("password minimal 8 karakter")
	}

	existing, err := u.accountRepo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Internal(err)
	}
	if existing != nil {
		return nil, apperr.Conflict("email sudah terdaftar")
	}

	pwHash, err := u.hasher.Hash(req.Password)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	now := u.now()
	account := &entity.Account{
		ID:           uuid.New(),
		Role:         entity.RoleTeacher,
		DisplayName:  displayName,
		Email:        &email,
		PasswordHash: &pwHash,
		Status:       entity.AccountStatusActive,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	var (
		result  *response.AuthResult
		failure *apperr.Error
	)
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		if err := r.Accounts.Create(ctx, account); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				failure = apperr.Conflict("email sudah terdaftar")
				return nil
			}
			return err
		}

		res, _, err := u.issueSession(ctx, r, account, uuid.New())
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if failure != nil {
		return nil, failure
	}

	return result, nil
}

// StudentRegister mendaftarkan akun siswa baru dengan PIN dan langsung membuat sesi awal.
func (u *AuthUsecase) StudentRegister(ctx context.Context, req request.RegisterStudentRequest) (*response.AuthResult, error) {
	displayName := strings.TrimSpace(req.DisplayName)
	studentCode := strings.ToUpper(strings.TrimSpace(req.StudentCode))
	pin := strings.TrimSpace(req.PIN)

	if displayName == "" {
		return nil, apperr.BadRequest("nama siswa tidak boleh kosong")
	}
	if studentCode == "" {
		return nil, apperr.BadRequest("kode siswa tidak boleh kosong")
	}
	if len(pin) < 4 || len(pin) > 8 {
		return nil, apperr.BadRequest("PIN harus 4 sampai 8 digit")
	}

	existing, err := u.accountRepo.FindByStudentCode(ctx, studentCode)
	if err != nil && !errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Internal(err)
	}
	if existing != nil {
		return nil, apperr.Conflict("kode siswa sudah digunakan")
	}

	pinHash, err := u.hasher.Hash(pin)
	if err != nil {
		return nil, apperr.Internal(err)
	}

	now := u.now()
	account := &entity.Account{
		ID:          uuid.New(),
		Role:        entity.RoleStudent,
		DisplayName: displayName,
		StudentCode: &studentCode,
		PINHash:     &pinHash,
		Status:      entity.AccountStatusActive,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	var (
		result  *response.AuthResult
		failure *apperr.Error
	)
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		if err := r.Accounts.Create(ctx, account); err != nil {
			if errors.Is(err, repository.ErrConflict) {
				failure = apperr.Conflict("kode siswa sudah digunakan")
				return nil
			}
			return err
		}

		res, _, err := u.issueSession(ctx, r, account, uuid.New())
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if failure != nil {
		return nil, failure
	}

	return result, nil
}

// login memverifikasi hash rahasia, memeriksa status akun, dan menerbitkan pasangan token baru.
func (u *AuthUsecase) login(ctx context.Context, key, secret string, account *entity.Account) (*response.AuthResult, error) {
	var encoded *string
	if account.Role == entity.RoleTeacher {
		encoded = account.PasswordHash
	} else {
		encoded = account.PINHash
	}
	if encoded == nil {
		return nil, apperr.InvalidCredentials()
	}

	ok, err := u.hasher.Verify(secret, *encoded)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if !ok {
		u.guard.Fail(key)
		return nil, apperr.InvalidCredentials()
	}
	u.guard.Succeed(key)

	if account.Status != entity.AccountStatusActive {
		return nil, apperr.AccountSuspended()
	}

	var result *response.AuthResult
	err = u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		res, _, err := u.issueSession(ctx, r, account, uuid.New())
		if err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return result, nil
}

// issueSession menyimpan sesi refresh token ke database dan menandatangani access token JWT.
func (u *AuthUsecase) issueSession(
	ctx context.Context,
	r repository.RepoSet,
	account *entity.Account,
	familyID uuid.UUID,
) (*response.AuthResult, *entity.AuthSession, error) {
	rawRefresh, refreshHash, err := token.GenerateRefreshToken()
	if err != nil {
		return nil, nil, err
	}

	now := u.now()
	session := &entity.AuthSession{
		ID:               uuid.New(),
		FamilyID:         familyID,
		AccountID:        account.ID,
		RefreshTokenHash: refreshHash,
		ExpiresAt:        now.Add(u.refreshTTL),
		CreatedAt:        now,
	}
	if err := r.Sessions.Create(ctx, session); err != nil {
		return nil, nil, err
	}

	access, _, err := u.tokens.IssueAccessToken(account.ID, session.ID, account.Role)
	if err != nil {
		return nil, nil, err
	}

	return &response.AuthResult{
		AccessToken:           access,
		AccessTokenExpiresIn:  int(u.accessTTL.Seconds()),
		RefreshToken:          rawRefresh,
		RefreshTokenExpiresIn: int(u.refreshTTL.Seconds()),
		User:                  userInfo(account),
	}, session, nil
}

// Refresh merotasi refresh token dan mencabut seluruh family sesi jika terdeteksi replay token lama.
func (u *AuthUsecase) Refresh(ctx context.Context, rawToken string) (*response.AuthResult, error) {
	hash := token.HashRefreshToken(rawToken)

	var (
		result  *response.AuthResult
		failure *apperr.Error
	)
	err := u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		now := u.now()

		old, err := r.Sessions.FindByTokenHashForUpdate(ctx, hash)
		if errors.Is(err, repository.ErrNotFound) {
			failure = apperr.Unauthenticated()
			return nil
		}
		if err != nil {
			return err
		}

		revokeFamily := func() error {
			_, err := r.Sessions.RevokeFamily(ctx, old.FamilyID, now)
			return err
		}

		if old.RevokedAt != nil {
			if old.ReplacedBySessionID != nil {
				if err := revokeFamily(); err != nil {
					return err
				}
			}
			failure = apperr.TokenRevoked()
			return nil
		}
		if !old.ExpiresAt.After(now) {
			failure = apperr.TokenExpired()
			return nil
		}

		account, err := u.accountRepo.FindByID(ctx, old.AccountID)
		if err != nil && !errors.Is(err, repository.ErrNotFound) {
			return err
		}
		if account == nil || account.Status != entity.AccountStatusActive {
			if err := revokeFamily(); err != nil {
				return err
			}
			failure = apperr.AccountSuspended()
			return nil
		}

		res, newSession, err := u.issueSession(ctx, r, account, old.FamilyID)
		if err != nil {
			return err
		}
		if err := r.Sessions.MarkRotated(ctx, old.ID, newSession.ID, now); err != nil {
			return err
		}
		result = res
		return nil
	})
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if failure != nil {
		return nil, failure
	}
	return result, nil
}

// Logout mencabut seluruh sesi dalam satu family berdasarkan refresh token yang dikirim.
func (u *AuthUsecase) Logout(ctx context.Context, rawToken string) error {
	hash := token.HashRefreshToken(rawToken)

	err := u.txManager.WithinTx(ctx, func(r repository.RepoSet) error {
		session, err := r.Sessions.FindByTokenHashForUpdate(ctx, hash)
		if errors.Is(err, repository.ErrNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		_, err = r.Sessions.RevokeFamily(ctx, session.FamilyID, u.now())
		return err
	})
	if err != nil {
		return apperr.Internal(err)
	}
	return nil
}

// Authenticate memvalidasi access token JWT serta memastikan sesi dan akun di database masih aktif.
func (u *AuthUsecase) Authenticate(ctx context.Context, rawAccessToken string) (*response.Principal, error) {
	claims, err := u.tokens.ParseAccessToken(rawAccessToken)
	if err != nil {
		if errors.Is(err, token.ErrExpired) {
			return nil, apperr.TokenExpired()
		}
		return nil, apperr.Unauthenticated()
	}

	accountID, errAccount := uuid.Parse(claims.Subject)
	sessionID, errSession := uuid.Parse(claims.SessionID)
	if errAccount != nil || errSession != nil {
		return nil, apperr.Unauthenticated()
	}

	session, err := u.sessionRepo.FindByID(ctx, sessionID)
	if errors.Is(err, repository.ErrNotFound) || (err == nil && session.AccountID != accountID) {
		return nil, apperr.Unauthenticated()
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if session.RevokedAt != nil {
		return nil, apperr.TokenRevoked()
	}
	if !session.ExpiresAt.After(u.now()) {
		return nil, apperr.TokenExpired()
	}

	account, err := u.accountRepo.FindByID(ctx, accountID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Unauthenticated()
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if account.Status != entity.AccountStatusActive {
		return nil, apperr.AccountSuspended()
	}
	if account.Role != claims.Role {
		return nil, apperr.TokenExpired()
	}

	return &response.Principal{UserID: accountID, SessionID: sessionID, Role: account.Role}, nil
}

// Me mengambil profil akun milik pengguna yang sedang terautentikasi.
func (u *AuthUsecase) Me(ctx context.Context, p *response.Principal) (*response.MeResult, error) {
	account, err := u.accountRepo.FindByID(ctx, p.UserID)
	if errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Unauthenticated()
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return &response.MeResult{User: userInfo(account)}, nil
}

// userInfo memetakan entity Account menjadi DTO AuthenticatedUser.
func userInfo(account *entity.Account) response.AuthenticatedUser {
	return response.AuthenticatedUser{
		ID: account.ID, DisplayName: account.DisplayName, Email: account.Email,
		InstitutionName: nil,
		Role:            strings.ToLower(account.Role),
	}
}

// loginLookupError menjalankan DummyVerify saat akun tidak ditemukan untuk mencegah timing attack.
func (u *AuthUsecase) loginLookupError(key, secret string, err error) (*response.AuthResult, error) {
	if !errors.Is(err, repository.ErrNotFound) {
		return nil, apperr.Internal(err)
	}
	u.hasher.DummyVerify(secret)
	u.guard.Fail(key)
	return nil, apperr.InvalidCredentials()
}
