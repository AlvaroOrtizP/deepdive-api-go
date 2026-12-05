package auth

import (
	"testing"
	"time"
)

func TestRateLimiterBloqueaTrasCincoFallos(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter()
	limiter.now = func() time.Time { return now }

	const key = "login:alice"
	for i := 0; i < maxAttempts-1; i++ {
		limiter.Record(key)
		if blocked, _ := limiter.Blocked(key); blocked {
			t.Fatalf("blocked after %d attempts, want not blocked", i+1)
		}
	}

	limiter.Record(key)
	blocked, retry := limiter.Blocked(key)
	if !blocked {
		t.Fatal("expected blocked after maxAttempts failures")
	}
	if retry <= 0 || retry > int64(blockDuration/time.Second) {
		t.Fatalf("retry got %d, want between 1 and %d", retry, int64(blockDuration/time.Second))
	}
}

func TestRateLimiterDesbloqueaTrasDuracion(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter()
	limiter.now = func() time.Time { return now }

	const key = "login:alice"
	for i := 0; i < maxAttempts; i++ {
		limiter.Record(key)
	}

	now = now.Add(blockDuration + time.Second)
	if blocked, _ := limiter.Blocked(key); blocked {
		t.Fatal("expected unblocked after block duration")
	}
}

func TestRateLimiterReiniciaVentana(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter()
	limiter.now = func() time.Time { return now }

	const key = "login:alice"
	for i := 0; i < maxAttempts-1; i++ {
		limiter.Record(key)
	}

	now = now.Add(attemptWindow + time.Second)
	if blocked, _ := limiter.Blocked(key); blocked {
		t.Fatal("expected unblocked after window")
	}

	limiter.Record(key)
	blocked, _ := limiter.Blocked(key)
	if blocked {
		t.Fatal("fresh window must not be blocked after a single failure")
	}
}

func TestRateLimiterReset(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	limiter := NewRateLimiter()
	limiter.now = func() time.Time { return now }

	const key = "login:alice"
	for i := 0; i < maxAttempts-1; i++ {
		limiter.Record(key)
	}
	limiter.Reset(key)
	for i := 0; i < maxAttempts-1; i++ {
		limiter.Record(key)
	}

	if blocked, _ := limiter.Blocked(key); blocked {
		t.Fatal("expected reset to clear previous attempts")
	}
}
