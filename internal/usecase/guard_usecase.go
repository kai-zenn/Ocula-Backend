package usecase

import (
	"time"

	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/ratelimit"
)

// LoginGuard melindungi endpoint login dari brute-force menggunakan rate limiter per menit dan lockout kegagalan beruntun.
type LoginGuard struct {
	limiter *ratelimit.Limiter
	tracker *ratelimit.FailureTracker
}

// NewLoginGuard membuat instance LoginGuard dengan konfigurasi batas percobaan login per menit dan jendela lockout standar.
func NewLoginGuard(perMinute int) *LoginGuard {
	return &LoginGuard{
		limiter: ratelimit.NewLimiter(perMinute, time.Minute),
		tracker: ratelimit.NewFailureTracker(5, 30*time.Second, 15*time.Minute),
	}
}

// NewLoginGuardWith membuat instance LoginGuard dengan Limiter dan FailureTracker kustom.
func NewLoginGuardWith(limiter *ratelimit.Limiter, tracker *ratelimit.FailureTracker) *LoginGuard {
	return &LoginGuard{limiter: limiter, tracker: tracker}
}

// Check memeriksa apakah kunci identitas sedang diblokir sementara atau melewati batas frekuensi login.
func (g *LoginGuard) Check(key string) *apperr.Error {
	if g == nil {
		return nil
	}
	if remaining, blocked := g.tracker.Blocked(key); blocked {
		return apperr.RateLimited(remaining)
	}
	if ok, retryAfter := g.limiter.Allow(key); !ok {
		return apperr.RateLimited(retryAfter)
	}
	return nil
}

// Fail mencatat percobaan login yang gagal untuk menghitung ambang batas pemblokiran sementara.
func (g *LoginGuard) Fail(key string) {
	if g != nil {
		g.tracker.RecordFailure(key)
	}
}

// Succeed mereset penghitung kegagalan login setelah pengguna berhasil masuk.
func (g *LoginGuard) Succeed(key string) {
	if g != nil {
		g.tracker.Reset(key)
	}
}
