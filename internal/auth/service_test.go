package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type savedRefresh struct {
	userID int64
	hash   string
}

type fakeRepo struct {
	usersByUsername map[string]User
	usersByID       map[int64]User
	refreshByHash   map[string]RefreshToken
	revoked         map[int64]bool
	saved           []savedRefresh
	updatedPassword map[int64]string
}

func newFakeRepo(users ...User) *fakeRepo {
	repo := &fakeRepo{
		usersByUsername: map[string]User{},
		usersByID:       map[int64]User{},
		refreshByHash:   map[string]RefreshToken{},
		revoked:         map[int64]bool{},
		updatedPassword: map[int64]string{},
	}
	for _, user := range users {
		repo.usersByUsername[user.Username] = user
		repo.usersByID[user.ID] = user
	}
	return repo
}

func (f *fakeRepo) FindUserByUsername(_ context.Context, username string) (User, error) {
	user, ok := f.usersByUsername[username]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

func (f *fakeRepo) FindUserByID(_ context.Context, id int64) (User, error) {
	user, ok := f.usersByID[id]
	if !ok {
		return User{}, ErrNotFound
	}
	return user, nil
}

func (f *fakeRepo) SaveRefreshToken(_ context.Context, userID int64, tokenHash string, expiresAt time.Time, _, _ string) error {
	nextID := int64(len(f.saved) + 1)
	f.saved = append(f.saved, savedRefresh{userID: userID, hash: tokenHash})
	f.refreshByHash[tokenHash] = RefreshToken{ID: nextID, UserID: userID, ExpiresAt: expiresAt}
	return nil
}

func (f *fakeRepo) FindActiveRefreshToken(_ context.Context, tokenHash string) (RefreshToken, error) {
	token, ok := f.refreshByHash[tokenHash]
	if !ok || f.revoked[token.ID] {
		return RefreshToken{}, ErrNotFound
	}
	return token, nil
}

func (f *fakeRepo) RevokeRefreshToken(_ context.Context, id int64) error {
	f.revoked[id] = true
	return nil
}

func (f *fakeRepo) UpdatePassword(_ context.Context, userID int64, passwordHash string) error {
	f.updatedPassword[userID] = passwordHash
	user := f.usersByID[userID]
	user.PasswordHash = passwordHash
	user.PasswordChangeRequired = false
	f.usersByID[userID] = user
	f.usersByUsername[user.Username] = user
	return nil
}

func newTestService(t *testing.T, repo *fakeRepo) (*Service, time.Time) {
	t.Helper()
	now := time.Unix(1_700_000_000, 0)
	svc := NewService(
		repo,
		NewTokenService(secretOf(32), 24*time.Hour, 7*24*time.Hour),
		NewRateLimiter(),
		CookieSettings{Name: "refresh_token", Path: "/auth", HTTPOnly: true, SameSite: "None"},
	)
	svc.Now = func() time.Time { return now }
	return svc, now
}

func hashedPassword(t *testing.T, password string) string {
	t.Helper()
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("bcrypt: %v", err)
	}
	return string(hash)
}

func TestLoginOKEmiteTokensYCookie(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "alice",
		PasswordHash: hashedPassword(t, "secret"),
		Enabled:      true,
		Roles:        []string{"ROLE_USER"},
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	rec := httptest.NewRecorder()
	response, err := svc.Login(context.Background(), "alice", "secret", req, rec)
	if err != nil {
		t.Fatalf("login: %v", err)
	}

	if response.Username != "alice" || response.TokenType != "Bearer" {
		t.Fatalf("response got %+v", response)
	}
	if response.AccessToken == "" {
		t.Fatal("access token is empty")
	}
	if response.ExpiresIn != int64((24 * time.Hour).Milliseconds()) {
		t.Fatalf("expiresIn got %d", response.ExpiresIn)
	}
	if len(repo.saved) != 1 {
		t.Fatalf("saved refresh tokens got %d, want 1", len(repo.saved))
	}
	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "refresh_token" || cookies[0].Value == "" {
		t.Fatalf("expected refresh token cookie, got %v", cookies)
	}
	if !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("unexpected cookie attributes: %+v", cookies[0])
	}
	if got := cookies[0].Path; got != "/auth" {
		t.Fatalf("cookie path got %q", got)
	}
}

func TestLoginRechazaPasswordIncorrecto(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "alice",
		PasswordHash: hashedPassword(t, "secret"),
		Enabled:      true,
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	_, err := svc.Login(context.Background(), "alice", "wrong", httptest.NewRequest(http.MethodPost, "/auth/login", nil), httptest.NewRecorder())
	if err != ErrInvalidCredentials {
		t.Fatalf("got %v, want ErrInvalidCredentials", err)
	}
	if len(repo.saved) != 0 {
		t.Fatal("must not save a refresh token on failed login")
	}
}

func TestLoginRechazaUsuarioDeshabilitado(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "alice",
		PasswordHash: hashedPassword(t, "secret"),
		Enabled:      false,
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	_, err := svc.Login(context.Background(), "alice", "secret", httptest.NewRequest(http.MethodPost, "/auth/login", nil), httptest.NewRecorder())
	if err != ErrInvalidCredentials {
		t.Fatalf("got %v, want ErrInvalidCredentials", err)
	}
}

func TestLoginBloqueaTrasCincoFallos(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "alice",
		PasswordHash: hashedPassword(t, "secret"),
		Enabled:      true,
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	for i := 0; i < maxAttempts; i++ {
		_, err := svc.Login(context.Background(), "alice", "wrong", httptest.NewRequest(http.MethodPost, "/auth/login", nil), httptest.NewRecorder())
		if err != ErrInvalidCredentials {
			t.Fatalf("attempt %d: got %v", i+1, err)
		}
	}

	_, err := svc.Login(context.Background(), "alice", "secret", httptest.NewRequest(http.MethodPost, "/auth/login", nil), httptest.NewRecorder())
	var tooMany *TooManyAttemptsError
	if !errors.As(err, &tooMany) {
		t.Fatalf("got %v, want TooManyAttemptsError", err)
	}
}

func TestRefreshRotaElToken(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "alice",
		PasswordHash: hashedPassword(t, "secret"),
		Enabled:      true,
		Roles:        []string{"ROLE_USER"},
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	loginReq := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	loginRec := httptest.NewRecorder()
	if _, err := svc.Login(context.Background(), "alice", "secret", loginReq, loginRec); err != nil {
		t.Fatalf("login: %v", err)
	}

	refreshReq := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	refreshReq.AddCookie(loginRec.Result().Cookies()[0])
	refreshRec := httptest.NewRecorder()
	if _, err := svc.Refresh(context.Background(), refreshReq, refreshRec); err != nil {
		t.Fatalf("refresh: %v", err)
	}

	if len(repo.saved) != 2 {
		t.Fatalf("saved refresh tokens got %d, want 2", len(repo.saved))
	}
	revoked := 0
	for _, value := range repo.revoked {
		if value {
			revoked++
		}
	}
	if revoked != 1 {
		t.Fatalf("revoked tokens got %d, want 1", revoked)
	}
	cookies := refreshRec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value == "" {
		t.Fatal("refresh must set a new cookie")
	}
}

func TestRefreshRechazaTokenDesconocido(t *testing.T) {
	repo := newFakeRepo()
	svc, _ := newTestService(t, repo)

	req := httptest.NewRequest(http.MethodPost, "/auth/refresh", nil)
	req.AddCookie(&http.Cookie{Name: "refresh_token", Value: "unknown"})
	if _, err := svc.Refresh(context.Background(), req, httptest.NewRecorder()); err != ErrInvalidRefresh {
		t.Fatalf("got %v, want ErrInvalidRefresh", err)
	}
}

func TestLogoutRevocaYCierraCookie(t *testing.T) {
	user := User{
		ID:           1,
		Username:     "alice",
		PasswordHash: hashedPassword(t, "secret"),
		Enabled:      true,
		Roles:        []string{"ROLE_USER"},
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	loginRec := httptest.NewRecorder()
	if _, err := svc.Login(context.Background(), "alice", "secret", httptest.NewRequest(http.MethodPost, "/auth/login", nil), loginRec); err != nil {
		t.Fatalf("login: %v", err)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/auth/logout", nil)
	logoutReq.AddCookie(loginRec.Result().Cookies()[0])
	logoutRec := httptest.NewRecorder()
	svc.Logout(context.Background(), logoutReq, logoutRec)

	revoked := 0
	for _, value := range repo.revoked {
		if value {
			revoked++
		}
	}
	if revoked != 1 {
		t.Fatalf("revoked tokens got %d, want 1", revoked)
	}
	cookies := logoutRec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Value != "" || cookies[0].MaxAge > 0 {
		t.Fatalf("expected cookie removal, got %v", cookies)
	}
	if !strings.Contains(logoutRec.Header().Get("Set-Cookie"), "Expires=Thu, 01 Jan 1970 00:00:10 GMT") {
		t.Fatalf("unexpected Set-Cookie: %q", logoutRec.Header().Get("Set-Cookie"))
	}
}

func TestMeDevuelveRoles(t *testing.T) {
	user := User{
		ID:       1,
		Username: "alice",
		Enabled:  true,
		Roles:    []string{"ROLE_ADMIN", "ROLE_USER"},
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	profile, err := svc.Me(context.Background(), "alice")
	if err != nil {
		t.Fatalf("me: %v", err)
	}
	if profile.Username != "alice" || len(profile.Roles) != 2 {
		t.Fatalf("profile got %+v", profile)
	}
}

func TestChangePasswordActualizaHashYMarcaCambio(t *testing.T) {
	user := User{
		ID:                     1,
		Username:               "alice",
		PasswordHash:           hashedPassword(t, "old"),
		Enabled:                true,
		PasswordChangeRequired: true,
	}
	repo := newFakeRepo(user)
	svc, _ := newTestService(t, repo)

	if err := svc.ChangePassword(context.Background(), "alice", "new-password"); err != nil {
		t.Fatalf("change password: %v", err)
	}
	hash, ok := repo.updatedPassword[1]
	if !ok {
		t.Fatal("password was not updated")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("new-password")); err != nil {
		t.Fatalf("new hash does not match: %v", err)
	}
	if repo.usersByID[1].PasswordChangeRequired {
		t.Fatal("password_change_required must be cleared")
	}
}
