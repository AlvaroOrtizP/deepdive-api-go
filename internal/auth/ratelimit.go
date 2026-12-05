package auth

import (
	"sync"
	"time"
)

const (
	maxAttempts   = 5
	attemptWindow = 15 * time.Minute
	blockDuration = 30 * time.Minute
)

// RateLimiter acumula intentos fallidos de login por clave (usuario) y bloquea
// la clave durante 30 minutos tras 5 fallos en una ventana de 15 minutos.
type RateLimiter struct {
	mu       sync.Mutex
	attempts map[string]*attemptInfo
	now      func() time.Time
}

type attemptInfo struct {
	count        int
	lastAttempt  time.Time
	blockedUntil time.Time
}

// NewRateLimiter crea un limitador vacio.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{attempts: make(map[string]*attemptInfo), now: time.Now}
}

// Blocked indica si la clave esta bloqueada y, en ese caso, los segundos que
// faltan para poder reintentar.
func (l *RateLimiter) Blocked(key string) (bool, int64) {
	l.mu.Lock()
	defer l.mu.Unlock()

	info := l.attempts[key]
	if info == nil {
		return false, 0
	}

	now := l.now()
	if !info.blockedUntil.IsZero() && info.blockedUntil.After(now) {
		return true, retrySeconds(info.blockedUntil.Sub(now))
	}

	if !info.lastAttempt.IsZero() && info.lastAttempt.Add(attemptWindow).Before(now) {
		delete(l.attempts, key)
	}
	return false, 0
}

// Record registra un intento fallido. El quinto fallo activa el bloqueo.
func (l *RateLimiter) Record(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := l.now()
	info := l.attempts[key]
	if info == nil {
		l.attempts[key] = &attemptInfo{count: 1, lastAttempt: now}
		return
	}

	if !info.lastAttempt.IsZero() && info.lastAttempt.Add(attemptWindow).Before(now) {
		info.count = 1
		info.lastAttempt = now
		info.blockedUntil = time.Time{}
		return
	}

	info.count++
	info.lastAttempt = now
	if info.count >= maxAttempts {
		info.blockedUntil = now.Add(blockDuration)
	}
}

// Reset elimina los intentos de una clave (login correcto).
func (l *RateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

func retrySeconds(d time.Duration) int64 {
	seconds := int64(d / time.Second)
	if seconds < 0 {
		return 0
	}
	return seconds
}
