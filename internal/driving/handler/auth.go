package handler

import (
	"errors"
	"net/http"
	"strconv"

	"deepdive-api/internal/auth"
	appmw "deepdive-api/internal/driving/middleware"
)

// AuthHandler sirve las 5 rutas /auth/* que no forman parte del contrato
// OpenAPI congelado.
type AuthHandler struct {
	Svc *auth.Service
}

// NewAuthHandler construye el handler de autenticacion.
func NewAuthHandler(svc *auth.Service) *AuthHandler {
	return &AuthHandler{Svc: svc}
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type changePasswordRequest struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}

type authErrorResponse struct {
	Error string `json:"error"`
}

type authRateLimitResponse struct {
	Error      string `json:"error"`
	RetryAfter int64  `json:"retryAfter"`
}

type messageResponse struct {
	Message string `json:"message"`
}

// Login valida credenciales, aplica rate limit y fija la cookie de refresh.
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	if h.Svc == nil {
		writeJSON(w, http.StatusInternalServerError, authErrorResponse{Error: "Authentication unavailable"})
		return
	}

	request, err := decodeRequired[loginRequest](r, "username", "password")
	if err != nil {
		writeValidationError(w, err)
		return
	}

	response, err := h.Svc.Login(r.Context(), request.Username, request.Password, r, w)
	if err != nil {
		var tooMany *auth.TooManyAttemptsError
		switch {
		case errors.As(err, &tooMany):
			w.Header().Set("Retry-After", strconv.FormatInt(tooMany.RetryAfter, 10))
			writeJSON(w, http.StatusTooManyRequests, authRateLimitResponse{
				Error:      "Too many login attempts. Try again later.",
				RetryAfter: tooMany.RetryAfter,
			})
		case errors.Is(err, auth.ErrInvalidCredentials):
			writeJSON(w, http.StatusUnauthorized, authErrorResponse{Error: "Invalid username or password"})
		default:
			writeJSON(w, http.StatusInternalServerError, authErrorResponse{Error: "Authentication failed"})
		}
		return
	}

	writeJSON(w, http.StatusOK, response)
}

// Refresh rota la cookie de refresh y devuelve un access token nuevo.
func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	if h.Svc == nil {
		writeJSON(w, http.StatusUnauthorized, authErrorResponse{Error: "Invalid or expired refresh token"})
		return
	}

	response, err := h.Svc.Refresh(r.Context(), r, w)
	if err != nil {
		writeJSON(w, http.StatusUnauthorized, authErrorResponse{Error: "Invalid or expired refresh token"})
		return
	}

	writeJSON(w, http.StatusOK, response)
}

// Me devuelve el perfil del usuario autenticado.
func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	principal, ok := appmw.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, authErrorResponse{Error: "Not authenticated"})
		return
	}

	if principal.Username == "local-dev" {
		writeJSON(w, http.StatusOK, auth.UserProfile{
			Username: principal.Username,
			Roles:    []string{"ROLE_ADMIN"},
		})
		return
	}

	if h.Svc == nil {
		writeJSON(w, http.StatusInternalServerError, authErrorResponse{Error: "Failed to load profile"})
		return
	}
	profile, err := h.Svc.Me(r.Context(), principal.Username)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, authErrorResponse{Error: "Failed to load profile"})
		return
	}

	writeJSON(w, http.StatusOK, profile)
}

// Logout revoca el refresh token y limpia la cookie.
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	if h.Svc != nil {
		h.Svc.Logout(r.Context(), r, w)
	}
	writeJSON(w, http.StatusOK, messageResponse{Message: "Logged out successfully"})
}

// ChangePassword actualiza el password del usuario autenticado.
func (h *AuthHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	principal, ok := appmw.PrincipalFrom(r.Context())
	if !ok {
		writeJSON(w, http.StatusUnauthorized, authErrorResponse{Error: "Not authenticated"})
		return
	}

	request, err := decodeRequired[changePasswordRequest](r, "currentPassword", "newPassword")
	if err != nil {
		writeValidationError(w, err)
		return
	}
	if len([]rune(request.NewPassword)) < 8 {
		writeJSON(w, http.StatusBadRequest, messageResponse{
			Message: "El campo newPassword debe tener al menos 8 caracteres.",
		})
		return
	}
	if h.Svc == nil {
		writeJSON(w, http.StatusBadRequest, authErrorResponse{Error: "Failed to change password"})
		return
	}

	if err := h.Svc.ChangePassword(r.Context(), principal.Username, request.NewPassword); err != nil {
		writeJSON(w, http.StatusBadRequest, authErrorResponse{Error: "Failed to change password"})
		return
	}

	writeJSON(w, http.StatusOK, messageResponse{Message: "Password changed successfully"})
}

func writeValidationError(w http.ResponseWriter, err error) {
	var validation ValidationError
	if errors.As(err, &validation) {
		writeJSON(w, http.StatusBadRequest, messageResponse{Message: validation.Message})
		return
	}
	writeJSON(w, http.StatusBadRequest, messageResponse{Message: "El cuerpo de la peticion no es valido."})
}
