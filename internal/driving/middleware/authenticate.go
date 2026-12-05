package middleware

import (
	"net"
	"net/http"
	"strings"

	"deepdive-api/internal/auth"
	"deepdive-api/internal/config"
)

const (
	authHeader   = "Authorization"
	tokenPrefix  = "Bearer "
	devPrincipal = "local-dev"
	devRole      = "ROLE_ADMIN"
)

// Authenticate interpreta la cabecera Authorization: Bearer <token>. Un token
// ausente, vacio o invalido deja la peticion anonima (Q15). Con un token valido
// carga el usuario en BD y usa los roles del token. Despues aplica el bypass
// local de desarrollo si procede. Un JWT valido siempre gana al bypass.
func Authenticate(svc *auth.Service, cfg *config.Config) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !cfg.Security.Enabled {
				next.ServeHTTP(w, r)
				return
			}

			if principal := principalFromToken(r, svc); principal != nil {
				r = r.WithContext(WithPrincipal(r.Context(), principal))
			} else if bypassAccepts(cfg, r) {
				r = r.WithContext(WithPrincipal(r.Context(), &Principal{
					Username: devPrincipal,
					Roles:    []string{devRole},
				}))
			}

			next.ServeHTTP(w, r)
		})
	}
}

func principalFromToken(r *http.Request, svc *auth.Service) *Principal {
	header := r.Header.Get(authHeader)
	if !strings.HasPrefix(header, tokenPrefix) {
		return nil
	}
	token := strings.TrimSpace(strings.TrimPrefix(header, tokenPrefix))
	if token == "" || svc == nil || svc.Repo == nil {
		return nil
	}

	claims, err := svc.Tokens.Parse(token)
	if err != nil {
		return nil
	}
	user, err := svc.Repo.FindUserByUsername(r.Context(), claims.Subject)
	if err != nil || !user.Enabled {
		return nil
	}

	return &Principal{Username: claims.Subject, Roles: claims.Roles}
}

func bypassAccepts(cfg *config.Config, r *http.Request) bool {
	if !cfg.Security.LocalAuthBypass {
		return false
	}
	if cfg.Security.Profile != "local" {
		return false
	}
	if !cfg.Security.LocalAuthBypassLoopbackOnly {
		return true
	}
	return isLoopback(r.RemoteAddr)
}

func isLoopback(remoteAddr string) bool {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}
	host = strings.Trim(host, "[]")
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
