package ratelimit

import (
	"sync"
	"time"
)

// Limiter membatasi jumlah permintaan per kunci dalam jendela waktu geser (sliding window) secara in-memory.
type Limiter struct {
	mu        sync.Mutex
	limit     int
	window    time.Duration
	hits      map[string][]time.Time
	now       func() time.Time
	nextSweep time.Time
}

// NewLimiter membuat instance Limiter baru dengan batas jumlah hit per durasi window.
func NewLimiter(limit int, window time.Duration) *Limiter {
	if limit < 1 {
		limit = 1
	}
	return &Limiter{limit: limit, window: window, hits: make(map[string][]time.Time), now: time.Now}
}

// Allow memeriksa apakah kunci masih memiliki kuota request dan mengembalikan durasi tunggu jika penuh.
func (l *Limiter) Allow(key string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	l.sweep(now)

	cutoff := now.Add(-l.window)
	hits := l.hits[key]
	i := 0
	for i < len(hits) && !hits[i].After(cutoff) {
		i++
	}
	hits = hits[i:]

	if len(hits) >= l.limit {
		l.hits[key] = hits
		return false, hits[0].Add(l.window).Sub(now)
	}
	l.hits[key] = append(hits, now)
	return true, 0
}

// sweep membersihkan entri kunci yang sudah kedaluwarsa dari memori secara berkala.
func (l *Limiter) sweep(now time.Time) {
	if now.Before(l.nextSweep) {
		return
	}
	l.nextSweep = now.Add(l.window)
	cutoff := now.Add(-l.window)
	for key, hits := range l.hits {
		if len(hits) == 0 || !hits[len(hits)-1].After(cutoff) {
			delete(l.hits, key)
		}
	}
}

// FailureTracker melacak kegagalan autentikasi beruntun dan menerapkan blokir sementara (exponential backoff).
type FailureTracker struct {
	mu        sync.Mutex
	threshold int
	base      time.Duration
	max       time.Duration
	entries   map[string]*failureEntry
	now       func() time.Time
	nextSweep time.Time
}

// failureEntry menyimpan jumlah kegagalan beruntun dan batas waktu blokir untuk satu kunci.
type failureEntry struct {
	count        int
	last         time.Time
	blockedUntil time.Time
}

// NewFailureTracker membuat instance FailureTracker dengan ambang batas gagal dan durasi lockout awal/maksimum.
func NewFailureTracker(threshold int, base, max time.Duration) *FailureTracker {
	if threshold < 1 {
		threshold = 1
	}
	return &FailureTracker{
		threshold: threshold,
		base:      base,
		max:       max,
		entries:   make(map[string]*failureEntry),
		now:       time.Now,
	}
}

// Blocked memeriksa apakah kunci sedang dalam masa blokir dan mengembalikan sisa durasinya.
func (t *FailureTracker) Blocked(key string) (time.Duration, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()

	e := t.entries[key]
	if e == nil {
		return 0, false
	}
	now := t.now()
	if e.blockedUntil.After(now) {
		return e.blockedUntil.Sub(now), true
	}
	return 0, false
}

// RecordFailure mencatat satu kegagalan baru dan menggandakan durasi blokir jika melewati ambang batas.
func (t *FailureTracker) RecordFailure(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()

	now := t.now()
	t.sweep(now)

	e := t.entries[key]
	if e == nil {
		e = &failureEntry{}
		t.entries[key] = e
	}
	if !e.last.IsZero() && now.Sub(e.last) > t.decay() {
		e.count = 0
	}
	e.count++
	e.last = now

	if e.count >= t.threshold {
		d := t.base
		for i := t.threshold; i < e.count && d < t.max; i++ {
			d *= 2
		}
		if d > t.max {
			d = t.max
		}
		e.blockedUntil = now.Add(d)
	}
}

// Reset menghapus catatan kegagalan setelah percobaan autentikasi berhasil.
func (t *FailureTracker) Reset(key string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	delete(t.entries, key)
}

// decay menentukan batas waktu kedaluwarsa catatan kegagalan yang tidak aktif.
func (t *FailureTracker) decay() time.Duration { return 2 * t.max }

// sweep membersihkan catatan kegagalan lama dari memori secara berkala.
func (t *FailureTracker) sweep(now time.Time) {
	if now.Before(t.nextSweep) {
		return
	}
	t.nextSweep = now.Add(t.decay())
	for key, e := range t.entries {
		if now.Sub(e.last) > t.decay() && !e.blockedUntil.After(now) {
			delete(t.entries, key)
		}
	}
}
