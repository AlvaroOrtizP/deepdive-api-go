package auth

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

var (
	// ErrNotFound indica que el usuario o el refresh token no existe.
	ErrNotFound = errors.New("not found")
	// ErrInvalidCredentials se devuelve en un login con usuario o password incorrectos.
	ErrInvalidCredentials = errors.New("invalid username or password")
	// ErrInvalidRefresh se devuelve cuando la cookie de refresh no es valida.
	ErrInvalidRefresh = errors.New("invalid or expired refresh token")
)

// TooManyAttemptsError indica que el login esta bloqueado por rate limit.
type TooManyAttemptsError struct {
	RetryAfter int64
}

func (e *TooManyAttemptsError) Error() string { return "too many login attempts" }

// User es la vista de app_user que necesita la autenticacion.
type User struct {
	ID                     int64
	Username               string
	PasswordHash           string
	Enabled                bool
	PasswordChangeRequired bool
	Roles                  []string
}

// RefreshToken representa una fila activa de refresh_token.
type RefreshToken struct {
	ID        int64
	UserID    int64
	ExpiresAt time.Time
}

// Repository es el puerto de persistencia de autenticacion.
type Repository interface {
	FindUserByUsername(ctx context.Context, username string) (User, error)
	FindUserByID(ctx context.Context, id int64) (User, error)
	SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, ip, userAgent string) error
	FindActiveRefreshToken(ctx context.Context, tokenHash string) (RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, id int64) error
	UpdatePassword(ctx context.Context, userID int64, passwordHash string) error
}

// CookieSettings contiene los atributos de la cookie refresh_token. Domain se
// guarda solo de forma informativa: D8 exige no fijar Domain.
type CookieSettings struct {
	Name     string
	Path     string
	Domain   string
	Secure   bool
	HTTPOnly bool
	SameSite string
}

// AuthResponse es el DTO devuelto por login y refresh.
type AuthResponse struct {
	AccessToken            string   `json:"accessToken"`
	ExpiresIn              int64    `json:"expiresIn"`
	TokenType              string   `json:"tokenType"`
	Username               string   `json:"username"`
	Roles                  []string `json:"roles"`
	PasswordChangeRequired bool     `json:"passwordChangeRequired"`
}

// UserProfile es el DTO devuelto por /auth/me.
type UserProfile struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
}

// Service agrupa los casos de uso de autenticacion.
type Service struct {
	Repo    Repository
	Tokens  *TokenService
	Limiter *RateLimiter
	Cookie  CookieSettings
	Now     func() time.Time
}

// NewService construye el servicio de autenticacion.
func NewService(repo Repository, tokens *TokenService, limiter *RateLimiter, cookie CookieSettings) *Service {
	if limiter == nil {
		limiter = NewRateLimiter()
	}
	return &Service{
		Repo:    repo,
		Tokens:  tokens,
		Limiter: limiter,
		Cookie:  cookie,
		Now:     time.Now,
	}
}

// Login valida usuario/password con BCrypt, aplica rate limit y emite la pareja
// de tokens. Fija la cookie de refresh en la respuesta.
func (s *Service) Login(ctx context.Context, username, password string, r *http.Request, w http.ResponseWriter) (AuthResponse, error) {
	key := "login:" + username
	if blocked, retryAfter := s.Limiter.Blocked(key); blocked {
		return AuthResponse{}, &TooManyAttemptsError{RetryAfter: retryAfter}
	}

	user, err := s.Repo.FindUserByUsername(ctx, username)
	if err != nil || !user.Enabled {
		s.Limiter.Record(key)
		return AuthResponse{}, ErrInvalidCredentials
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		s.Limiter.Record(key)
		return AuthResponse{}, ErrInvalidCredentials
	}

	s.Limiter.Reset(key)
	response, refreshToken, err := s.issue(ctx, user, r)
	if err != nil {
		return AuthResponse{}, err
	}
	s.setRefreshCookie(w, r, refreshToken)
	return response, nil
}

// Refresh rota el refresh token de la cookie: revoca el antiguo, guarda el
// nuevo y devuelve un access token renovado.
func (s *Service) Refresh(ctx context.Context, r *http.Request, w http.ResponseWriter) (AuthResponse, error) {
	token := cookieValue(r, s.cookieName())
	if token == "" {
		return AuthResponse{}, ErrInvalidRefresh
	}

	stored, err := s.Repo.FindActiveRefreshToken(ctx, s.Tokens.HashToken(token))
	if err != nil {
		return AuthResponse{}, ErrInvalidRefresh
	}
	if !stored.ExpiresAt.After(s.now()) {
		return AuthResponse{}, ErrInvalidRefresh
	}

	user, err := s.Repo.FindUserByID(ctx, stored.UserID)
	if err != nil || !user.Enabled {
		return AuthResponse{}, ErrInvalidRefresh
	}

	if err := s.Repo.RevokeRefreshToken(ctx, stored.ID); err != nil {
		return AuthResponse{}, ErrInvalidRefresh
	}

	response, newRefreshToken, err := s.issue(ctx, user, r)
	if err != nil {
		return AuthResponse{}, ErrInvalidRefresh
	}
	s.setRefreshCookie(w, r, newRefreshToken)
	return response, nil
}

// Logout revoca el refresh token de la cookie (si existe) y la limpia.
func (s *Service) Logout(ctx context.Context, r *http.Request, w http.ResponseWriter) {
	if token := cookieValue(r, s.cookieName()); token != "" {
		if stored, err := s.Repo.FindActiveRefreshToken(ctx, s.Tokens.HashToken(token)); err == nil {
			_ = s.Repo.RevokeRefreshToken(ctx, stored.ID)
		}
	}
	s.clearRefreshCookie(w, r)
}

// Me devuelve el perfil del usuario con los roles de la base de datos.
func (s *Service) Me(ctx context.Context, username string) (UserProfile, error) {
	user, err := s.Repo.FindUserByUsername(ctx, username)
	if err != nil {
		return UserProfile{}, err
	}
	return UserProfile{Username: user.Username, Roles: rolesOrEmpty(user.Roles)}, nil
}

// ChangePassword actualiza el password con BCrypt y marca
// password_change_required=false. El currentPassword no se compara (Q8).
func (s *Service) ChangePassword(ctx context.Context, username, newPassword string) error {
	user, err := s.Repo.FindUserByUsername(ctx, username)
	if err != nil {
		return err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	return s.Repo.UpdatePassword(ctx, user.ID, string(hash))
}

func (s *Service) issue(ctx context.Context, user User, r *http.Request) (AuthResponse, string, error) {
	roles := rolesOrEmpty(user.Roles)

	accessToken, err := s.Tokens.GenerateAccessToken(user.Username, roles)
	if err != nil {
		return AuthResponse{}, "", err
	}
	refreshToken, err := s.Tokens.GenerateRefreshToken(user.Username)
	if err != nil {
		return AuthResponse{}, "", err
	}

	expiresAt := s.now().Add(s.Tokens.RefreshExpiration())
	if err := s.Repo.SaveRefreshToken(ctx, user.ID, s.Tokens.HashToken(refreshToken), expiresAt, remoteIP(r), r.UserAgent()); err != nil {
		return AuthResponse{}, "", err
	}

	return AuthResponse{
		AccessToken:            accessToken,
		ExpiresIn:              s.Tokens.Expiration().Milliseconds(),
		TokenType:              "Bearer",
		Username:               user.Username,
		Roles:                  roles,
		PasswordChangeRequired: user.PasswordChangeRequired,
	}, refreshToken, nil
}

func (s *Service) setRefreshCookie(w http.ResponseWriter, r *http.Request, token string) {
	maxAge := int(s.Tokens.RefreshExpiration() / time.Second)
	expires := s.now().Add(s.Tokens.RefreshExpiration())
	s.writeCookie(w, r, token, maxAge, expires)
}

func (s *Service) clearRefreshCookie(w http.ResponseWriter, r *http.Request) {
	// Tomcat serializa setMaxAge(0) con Expires=Thu, 01 Jan 1970 00:00:10 GMT.
	s.writeCookie(w, r, "", 0, time.Unix(10, 0).UTC())
}

// writeCookie replica el formato de Tomcat para que el arnes de paridad
// normalice la cabecera Set-Cookie igual que el baseline Java.
func (s *Service) writeCookie(w http.ResponseWriter, r *http.Request, value string, maxAge int, expires time.Time) {
	secure := s.Cookie.Secure && isHTTPS(r)
	sameSite := "Lax"
	if secure {
		sameSite = s.Cookie.SameSite
		if sameSite == "" {
			sameSite = "Lax"
		}
	}

	var b strings.Builder
	b.WriteString(s.cookieName())
	b.WriteString("=")
	b.WriteString(value)
	b.WriteString("; Max-Age=")
	b.WriteString(strconv.Itoa(maxAge))
	b.WriteString("; Expires=")
	b.WriteString(expires.UTC().Format(http.TimeFormat))
	b.WriteString("; Path=")
	b.WriteString(s.cookiePath())
	if secure {
		b.WriteString("; Secure")
	}
	if s.Cookie.HTTPOnly {
		b.WriteString("; HttpOnly")
	}
	b.WriteString("; SameSite=")
	b.WriteString(sameSite)

	w.Header().Add("Set-Cookie", b.String())
}

func (s *Service) cookieName() string {
	if s.Cookie.Name == "" {
		return "refresh_token"
	}
	return s.Cookie.Name
}

func (s *Service) cookiePath() string {
	if s.Cookie.Path == "" {
		return "/auth"
	}
	return s.Cookie.Path
}

func (s *Service) now() time.Time {
	if s.Now == nil {
		return time.Now()
	}
	return s.Now()
}

func cookieValue(r *http.Request, name string) string {
	for _, cookie := range r.Cookies() {
		if cookie.Name == name {
			return cookie.Value
		}
	}
	return ""
}

func remoteIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err == nil {
		return host
	}
	return r.RemoteAddr
}

func isHTTPS(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}
	return strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https")
}

func rolesOrEmpty(roles []string) []string {
	if roles == nil {
		return []string{}
	}
	return roles
}
