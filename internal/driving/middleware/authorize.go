package middleware

import (
	"net/http"
	"strings"

	"deepdive-api/internal/config"
)

// Authorize aplica la matriz de requestMatchers de SecurityConfig en el mismo
// orden. Si falta autenticacion o rol responde 403 sin cuerpo (D6).
func Authorize(cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cfg.Security.Enabled || r.Method == http.MethodOptions {
				next.ServeHTTP(w, r)
				return
			}

			principal, ok := PrincipalFrom(r.Context())
			if !ok {
				deny(w)
				return
			}
			if requiresAdmin(r.Method, r.URL.Path) && !principal.HasRole(devRole) {
				deny(w)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// requiresAdmin reproduce el orden de SecurityConfig. El primer matcher que gana
// es el que decide:
//   - GET /** (incluido /configuration y /version): autenticado, cualquier rol.
//   - logout/change-password: autenticado.
//   - /configuration/** no GET: ROLE_ADMIN.
//   - /fish/**, /fishing/** y /dailyDiving/** (cualquier metodo): autenticado.
//   - POST/PUT/PATCH/DELETE del resto: ROLE_ADMIN.
func requiresAdmin(method, path string) bool {
	if method == http.MethodGet {
		return false
	}
	if path == "/auth/logout" || path == "/auth/change-password" {
		return false
	}
	if under(path, "/configuration") {
		return true
	}
	if under(path, "/fish") || under(path, "/fishing") || under(path, "/dailyDiving") {
		return false
	}
	return true
}

func under(path, base string) bool {
	return path == base || strings.HasPrefix(path, base+"/")
}

func deny(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", noCache)
	w.WriteHeader(http.StatusForbidden)
}
