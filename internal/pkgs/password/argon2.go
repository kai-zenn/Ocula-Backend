package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// ErrInvalidHash menandakan format string hash Argon2id tidak valid atau korup.
var ErrInvalidHash = errors.New("password: invalid argon2id hash")

// Params menyimpan parameter biaya komputasi memori, iterasi, dan paralelisme untuk Argon2id.
type Params struct {
	MemoryKiB   uint32
	Iterations  uint32
	Parallelism uint8
	SaltLength  uint32
	KeyLength   uint32
}

// Hasher mengelola pembuatan dan verifikasi hash Argon2id beserta dummy hash untuk proteksi timing attack.
type Hasher struct {
	params    Params
	dummyHash string
}

// NewHasher memvalidasi parameter Argon2id dan menyiapkan dummy hash saat inisialisasi aplikasi.
func NewHasher(p Params) (*Hasher, error) {
	if p.SaltLength == 0 {
		p.SaltLength = 16
	}
	if p.KeyLength == 0 {
		p.KeyLength = 32
	}
	if p.Parallelism < 1 || p.Iterations < 1 || p.MemoryKiB < 8*uint32(p.Parallelism) {
		return nil, errors.New("password: invalid argon2 parameters")
	}
	h := &Hasher{params: p}
	dummy, err := h.Hash("dummy-secret-for-timing-equalization")
	if err != nil {
		return nil, err
	}
	h.dummyHash = dummy
	return h, nil
}

// Hash menghasilkan hash Argon2id berformat standar PHC dengan salt acak 16 byte.
func (h *Hasher) Hash(plain string) (string, error) {
	salt := make([]byte, h.params.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("password: generate salt: %w", err)
	}
	key := argon2.IDKey([]byte(plain), salt, h.params.Iterations, h.params.MemoryKiB, h.params.Parallelism, h.params.KeyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		h.params.MemoryKiB, h.params.Iterations, h.params.Parallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify membandingkan input plain text dengan hash Argon2id tersimpan secara constant-time.
func (h *Hasher) Verify(plain, encoded string) (bool, error) {
	p, salt, want, err := decode(encoded)
	if err != nil {
		return false, err
	}
	got := argon2.IDKey([]byte(plain), salt, p.Iterations, p.MemoryKiB, p.Parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1, nil
}

// DummyVerify menjalankan komputasi verifikasi palsu saat akun tidak ditemukan untuk menyamakan waktu respons.
func (h *Hasher) DummyVerify(plain string) {
	_, _ = h.Verify(plain, h.dummyHash)
}

// decode memecah string hash Argon2id berformat PHC menjadi parameter, salt, dan kunci hash mentah.
func decode(encoded string) (Params, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return Params{}, nil, nil, ErrInvalidHash
	}

	var version int
	if _, err := fmt.Sscanf(parts[2], "v=%d", &version); err != nil || version != argon2.Version {
		return Params{}, nil, nil, ErrInvalidHash
	}

	var p Params
	if _, err := fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &p.MemoryKiB, &p.Iterations, &p.Parallelism); err != nil {
		return Params{}, nil, nil, ErrInvalidHash
	}
	if p.Parallelism < 1 || p.Iterations < 1 || p.Iterations > 100 ||
		p.MemoryKiB < 8*uint32(p.Parallelism) || p.MemoryKiB > 1<<20 {
		return Params{}, nil, nil, ErrInvalidHash
	}

	salt, err := base64.RawStdEncoding.Strict().DecodeString(parts[4])
	if err != nil || len(salt) < 8 {
		return Params{}, nil, nil, ErrInvalidHash
	}
	key, err := base64.RawStdEncoding.Strict().DecodeString(parts[5])
	if err != nil || len(key) < 16 {
		return Params{}, nil, nil, ErrInvalidHash
	}
	return p, salt, key, nil
}
