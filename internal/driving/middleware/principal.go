// Package middleware contiene los filtros HTTP equivalentes a JwtAuthenticationFilter,
// LocalDevAuthenticationFilter, el rate limit y la configuracion de CORS de Spring.
package middleware

import "context"

// Principal es el usuario autenticado en la peticion actual.
type Principal struct {
	Username string
	Roles    []string
}

// HasRole indica si el principal tiene el rol indicado.
func (p *Principal) HasRole(role string) bool {
	for _, current := range p.Roles {
		if current == role {
			return true
		}
	}
	return false
}

type principalKey struct{}

// WithPrincipal inyecta el principal en el contexto de la peticion.
func WithPrincipal(ctx context.Context, principal *Principal) context.Context {
	return context.WithValue(ctx, principalKey{}, principal)
}

// PrincipalFrom extrae el principal del contexto, si existe.
func PrincipalFrom(ctx context.Context) (*Principal, bool) {
	principal, ok := ctx.Value(principalKey{}).(*Principal)
	return principal, ok && principal != nil
}
