package token

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// MinSecretLength adalah panjang minimum secret HMAC-SHA256 (32 byte / 256-bit).
const MinSecretLength = 32

var (
	// ErrInvalid menandakan token JWT tidak sah, salah tanda tangan, atau klaim tidak cocok.
	ErrInvalid = errors.New("token: invalid")
	// ErrExpired menandakan masa berlaku access token JWT sudah habis.
	ErrExpired = errors.New("token: expired")
)

// Claims mendefinisikan payload kustom yang disematkan di dalam access token JWT.
type Claims struct {
	Role      string `json:"role"`
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

// Config menyimpan konfigurasi penandatanganan dan masa berlaku access token JWT.
type Config struct {
	Secret    []byte
	Issuer    string
	Audience  string
	AccessTTL time.Duration
}

// Option mendefinisikan fungsi konfigurasi opsional untuk Manager.
type Option func(*Manager)

// WithClock menyuntikkan sumber waktu kustom ke Manager (berguna untuk pengujian unit test).
func WithClock(now func() time.Time) Option {
	return func(m *Manager) { m.now = now }
}

// Manager mengelola penerbitan dan verifikasi access token JWT menggunakan algoritma HS256.
type Manager struct {
	secret   []byte
	issuer   string
	audience string
	ttl      time.Duration
	now      func() time.Time
	parser   *jwt.Parser
}

// NewManager memvalidasi konfigurasi secret dan menginisialisasi parser JWT ketat.
func NewManager(cfg Config, opts ...Option) (*Manager, error) {
	if len(cfg.Secret) < MinSecretLength {
		return nil, fmt.Errorf("token: secret must be at least %d bytes", MinSecretLength)
	}
	if cfg.Issuer == "" || cfg.Audience == "" || cfg.AccessTTL <= 0 {
		return nil, errors.New("token: issuer, audience and a positive access TTL are required")
	}

	m := &Manager{
		secret:   append([]byte(nil), cfg.Secret...),
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		ttl:      cfg.AccessTTL,
		now:      time.Now,
	}
	for _, opt := range opts {
		opt(m)
	}

	m.parser = jwt.NewParser(
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(m.issuer),
		jwt.WithAudience(m.audience),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
		jwt.WithTimeFunc(m.now),
	)
	return m, nil
}

// IssueAccessToken menandatangani access token JWT baru yang mengikat userID, sessionID, dan role.
func (m *Manager) IssueAccessToken(userID, sessionID uuid.UUID, role string) (string, time.Time, error) {
	now := m.now().UTC()
	expiresAt := now.Add(m.ttl)

	claims := &Claims{
		Role:      role,
		SessionID: sessionID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    m.issuer,
			Subject:   userID.String(),
			Audience:  jwt.ClaimStrings{m.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expiresAt),
			ID:        uuid.NewString(),
		},
	}
	signed, err := jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("token: sign access token: %w", err)
	}
	return signed, expiresAt, nil
}

// ParseAccessToken memverifikasi tanda tangan serta klaim JWT dan memetakan error kedaluwarsa.
func (m *Manager) ParseAccessToken(raw string) (*Claims, error) {
	claims := &Claims{}
	_, err := m.parser.ParseWithClaims(raw, claims, func(*jwt.Token) (any, error) {
		return m.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpired
		}
		return nil, ErrInvalid
	}
	return claims, nil
}

// GenerateRefreshToken membuat token acak 32 byte untuk client beserta hash SHA-256-nya untuk database.
func GenerateRefreshToken() (raw string, hash string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", fmt.Errorf("token: generate refresh token: %w", err)
	}
	raw = base64.RawURLEncoding.EncodeToString(b)
	return raw, HashRefreshToken(raw), nil
}

// HashRefreshToken menghitung digest SHA-256 hex dari refresh token mentah.
func HashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
