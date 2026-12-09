package usecase

import (
	"time"

	"ocula-backend/internal/pkgs/apperr"
	"ocula-backend/internal/pkgs/ratelimit"
)

type LoginGuard struct {
	limiter *ratelimit.Limiter
	tracker *ratelimit.FailureTracker
}

func NewLoginGuard(perMinute int) *LoginGuard {
	return &LoginGuard{
		limiter: ratelimit.NewLimiter(perMinute, time.Minute),
		tracker: ratelimit.NewFailureTracker(5, 30*time.Second, 15*time.Minute),
	}
}

func NewLoginGuardWith(limiter *ratelimit.Limiter, tracker *ratelimit.FailureTracker) *LoginGuard {
	return &LoginGuard{limiter: limiter, tracker: tracker}
}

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

func (g *LoginGuard) Fail(key string) {
	if g != nil {
		g.tracker.RecordFailure(key)
	}
}

func (g *LoginGuard) Succeed(key string) {
	if g != nil {
		g.tracker.Reset(key)
	}
}
