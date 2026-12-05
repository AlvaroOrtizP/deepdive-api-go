package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"deepdive-api/internal/auth"
	"deepdive-api/internal/config"
)

type stubRepo struct {
	users map[string]auth.User
}

func (s *stubRepo) FindUserByUsername(_ context.Context, username string) (auth.User, error) {
	user, ok := s.users[username]
	if !ok {
		return auth.User{}, auth.ErrNotFound
	}
	return user, nil
}

func (s *stubRepo) FindUserByID(_ context.Context, id int64) (auth.User, error) {
	for _, user := range s.users {
		if user.ID == id {
			return user, nil
		}
	}
	return auth.User{}, auth.ErrNotFound
}

func (s *stubRepo) SaveRefreshToken(context.Context, int64, string, time.Time, string, string) error {
	return nil
}

func (s *stubRepo) FindActiveRefreshToken(context.Context, string) (auth.RefreshToken, error) {
	return auth.RefreshToken{}, auth.ErrNotFound
}

func (s *stubRepo) RevokeRefreshToken(context.Context, int64) error { return nil }

func (s *stubRepo) UpdatePassword(context.Context, int64, string) error { return nil }

func authServiceForTest(t *testing.T, users ...auth.User) *auth.Service {
	t.Helper()
	repo := &stubRepo{users: map[string]auth.User{}}
	for _, user := range users {
		repo.users[user.Username] = user
	}
	return auth.NewService(
		repo,
		auth.NewTokenService("0123456789abcdef0123456789abcdef", time.Hour, time.Hour),
		auth.NewRateLimiter(),
		auth.CookieSettings{Name: "refresh_token", Path: "/auth"},
	)
}

func bearerRequest(path, token string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("Authorization", "Bearer "+token)
	return req
}

func TestAuthenticateTokenValidoInyectaPrincipal(t *testing.T) {
	svc := authServiceForTest(t,
		auth.User{ID: 1, Username: "alice", Enabled: true, Roles: []string{"ROLE_USER"}},
		auth.User{ID: 2, Username: "bob", Enabled: true, Roles: []string{"ROLE_ADMIN"}},
	)
	token, err := svc.Tokens.GenerateAccessToken("alice", []string{"ROLE_USER"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	var principal *Principal
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		principal, _ = PrincipalFrom(r.Context())
	})

	cfg := &config.Config{Security: config.SecurityConfig{Enabled: true}}
	Authenticate(svc, cfg)(next).ServeHTTP(httptest.NewRecorder(), bearerRequest("/version", token))

	if principal == nil {
		t.Fatal("expected principal")
	}
	if principal.Username != "alice" || !principal.HasRole("ROLE_USER") {
		t.Fatalf("unexpected principal: %+v", principal)
	}
}

func TestAuthenticateTokenInvalidoQuedaAnonimo(t *testing.T) {
	svc := authServiceForTest(t, auth.User{ID: 1, Username: "alice", Enabled: true})

	var principal *Principal
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		principal, _ = PrincipalFrom(r.Context())
	})
	cfg := &config.Config{Security: config.SecurityConfig{Enabled: true}}

	Authenticate(svc, cfg)(next).ServeHTTP(httptest.NewRecorder(), bearerRequest("/version", "not-a-token"))
	if principal != nil {
		t.Fatalf("expected anonymous, got %+v", principal)
	}
}

func TestAuthenticateUsuarioDeshabilitadoQuedaAnonimo(t *testing.T) {
	svc := authServiceForTest(t, auth.User{ID: 1, Username: "alice", Enabled: false})
	token, err := svc.Tokens.GenerateAccessToken("alice", []string{"ROLE_USER"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	var principal *Principal
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		principal, _ = PrincipalFrom(r.Context())
	})
	cfg := &config.Config{Security: config.SecurityConfig{Enabled: true}}

	Authenticate(svc, cfg)(next).ServeHTTP(httptest.NewRecorder(), bearerRequest("/version", token))
	if principal != nil {
		t.Fatalf("expected anonymous, got %+v", principal)
	}
}

func TestAuthenticateBypassLocalSoloLoopback(t *testing.T) {
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		principal, _ := PrincipalFrom(r.Context())
		if principal == nil {
			t.Fatal("expected bypass principal")
		}
		if principal.Username != "local-dev" || !principal.HasRole("ROLE_ADMIN") {
			t.Fatalf("unexpected principal: %+v", principal)
		}
	})

	cfg := &config.Config{Security: config.SecurityConfig{
		Enabled:                     true,
		LocalAuthBypass:             true,
		LocalAuthBypassLoopbackOnly: true,
		Profile:                     "local",
	}}
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	req.RemoteAddr = "127.0.0.1:54321"

	Authenticate(nil, cfg)(next).ServeHTTP(httptest.NewRecorder(), req)
}

func TestAuthenticateBypassLocalRechazaRemoto(t *testing.T) {
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if principal, ok := PrincipalFrom(r.Context()); ok {
			t.Fatalf("expected anonymous, got %+v", principal)
		}
	})

	cfg := &config.Config{Security: config.SecurityConfig{
		Enabled:                     true,
		LocalAuthBypass:             true,
		LocalAuthBypassLoopbackOnly: true,
		Profile:                     "local",
	}}
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	req.RemoteAddr = "203.0.113.10:54321"

	Authenticate(nil, cfg)(next).ServeHTTP(httptest.NewRecorder(), req)
}

func TestAuthenticateBypassLocalExigePerfilLocal(t *testing.T) {
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		if principal, ok := PrincipalFrom(r.Context()); ok {
			t.Fatalf("expected anonymous, got %+v", principal)
		}
	})

	cfg := &config.Config{Security: config.SecurityConfig{
		Enabled:         true,
		LocalAuthBypass: true,
		Profile:         "prod",
	}}
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	req.RemoteAddr = "127.0.0.1:54321"

	Authenticate(nil, cfg)(next).ServeHTTP(httptest.NewRecorder(), req)
}

func TestAuthenticateJWTValidoGanaAlBypass(t *testing.T) {
	svc := authServiceForTest(t, auth.User{ID: 1, Username: "alice", Enabled: true, Roles: []string{"ROLE_USER"}})
	token, err := svc.Tokens.GenerateAccessToken("alice", []string{"ROLE_USER"})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		principal, _ := PrincipalFrom(r.Context())
		if principal == nil || principal.Username != "alice" {
			t.Fatalf("expected alice principal, got %+v", principal)
		}
	})

	cfg := &config.Config{Security: config.SecurityConfig{
		Enabled:                     true,
		LocalAuthBypass:             true,
		LocalAuthBypassLoopbackOnly: true,
		Profile:                     "local",
	}}
	req := bearerRequest("/version", token)
	req.RemoteAddr = "127.0.0.1:54321"

	Authenticate(svc, cfg)(next).ServeHTTP(httptest.NewRecorder(), req)
}
