package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/auth"
)

// AuthAdapter implementa auth.Repository sobre PostgreSQL.
type AuthAdapter struct {
	q Querier
}

// NewAuth construye el adaptador de autenticacion.
func NewAuth(q Querier) *AuthAdapter {
	return &AuthAdapter{q: q}
}

// FindUserByUsername busca un usuario por nombre e incluye sus roles.
func (a *AuthAdapter) FindUserByUsername(ctx context.Context, username string) (auth.User, error) {
	return a.findUser(ctx,
		`SELECT id, username, password, enabled, password_change_required
		 FROM app_user WHERE username = $1`, username)
}

// FindUserByID busca un usuario por id e incluye sus roles.
func (a *AuthAdapter) FindUserByID(ctx context.Context, id int64) (auth.User, error) {
	return a.findUser(ctx,
		`SELECT id, username, password, enabled, password_change_required
		 FROM app_user WHERE id = $1`, id)
}

func (a *AuthAdapter) findUser(ctx context.Context, query string, arg any) (auth.User, error) {
	var user auth.User
	err := a.q.QueryRow(ctx, query, arg).Scan(
		&user.ID,
		&user.Username,
		&user.PasswordHash,
		&user.Enabled,
		&user.PasswordChangeRequired,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.User{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.User{}, err
	}

	rows, err := a.q.Query(ctx,
		`SELECT r.name
		 FROM app_role r
		 JOIN user_roles ur ON ur.role_id = r.id
		 WHERE ur.user_id = $1
		 ORDER BY r.name`, user.ID)
	if err != nil {
		return auth.User{}, err
	}
	defer rows.Close()

	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return auth.User{}, err
		}
		user.Roles = append(user.Roles, name)
	}
	if err := rows.Err(); err != nil {
		return auth.User{}, err
	}
	return user, nil
}

// SaveRefreshToken guarda el hash SHA-256 del refresh token con su vencimiento.
func (a *AuthAdapter) SaveRefreshToken(ctx context.Context, userID int64, tokenHash string, expiresAt time.Time, ip, userAgent string) error {
	_, err := a.q.Exec(ctx,
		`INSERT INTO refresh_token
		   (user_id, token_hash, expires_at, revoked, ip_address, user_agent)
		 VALUES ($1, $2, $3, FALSE, $4, $5)`,
		userID, tokenHash, expiresAt, nullIfEmpty(ip), nullIfEmpty(userAgent))
	return err
}

// FindActiveRefreshToken busca un refresh token no revocado por su hash.
func (a *AuthAdapter) FindActiveRefreshToken(ctx context.Context, tokenHash string) (auth.RefreshToken, error) {
	var token auth.RefreshToken
	err := a.q.QueryRow(ctx,
		`SELECT id, user_id, expires_at
		 FROM refresh_token
		 WHERE token_hash = $1 AND revoked = FALSE`, tokenHash).
		Scan(&token.ID, &token.UserID, &token.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return auth.RefreshToken{}, auth.ErrNotFound
	}
	if err != nil {
		return auth.RefreshToken{}, err
	}
	return token, nil
}

// RevokeRefreshToken marca un refresh token como revocado.
func (a *AuthAdapter) RevokeRefreshToken(ctx context.Context, id int64) error {
	_, err := a.q.Exec(ctx,
		`UPDATE refresh_token
		 SET revoked = TRUE, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $1`, id)
	return err
}

// UpdatePassword actualiza el hash BCrypt y desactiva password_change_required.
func (a *AuthAdapter) UpdatePassword(ctx context.Context, userID int64, passwordHash string) error {
	_, err := a.q.Exec(ctx,
		`UPDATE app_user
		 SET password = $2, password_change_required = FALSE, updated_at = CURRENT_TIMESTAMP
		 WHERE id = $1`, userID, passwordHash)
	return err
}

func nullIfEmpty(value string) any {
	if value == "" {
		return nil
	}
	return value
}
