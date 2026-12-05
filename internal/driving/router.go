// Package driving monta el árbol de rutas HTTP. El contrato no usa prefijo
// /api/v1: las rutas se registran en la raíz, igual que el API Java.
package driving

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	apiembed "deepdive-api/api"
	"deepdive-api/internal/api"
	"deepdive-api/internal/auth"
	"deepdive-api/internal/config"
	"deepdive-api/internal/driving/handler"
	appmw "deepdive-api/internal/driving/middleware"
)

// NewRouter monta el contrato completo, las 5 rutas /auth/* y /version. Las
// rutas publicas (health, OpenAPI, login y refresh) quedan fuera del grupo
// protegido; el resto pasa por Authenticate + Authorize.
func NewRouter(cfg *config.Config, server *handler.Server, authService *auth.Service) http.Handler {
	r := chi.NewRouter()

	r.Use(appmw.CORS(cfg))
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(appmw.Authenticate(authService, cfg))

	// Rutas publicas.
	r.Get("/health", server.HealthCheck)
	r.Get("/v3/api-docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate")
		w.Header().Set("Content-Type", "application/yaml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(apiembed.SwaggerYAML)
	})
	swaggerUI := func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/v3/api-docs", http.StatusFound)
	}
	r.Get("/swagger-ui.html", swaggerUI)
	r.Get("/swagger-ui/*", swaggerUI)
	r.Get("/images/*", http.NotFound)

	// Autenticacion: login y refresh publicos; el resto exige sesion.
	authHandler := handler.NewAuthHandler(authService)
	r.Route("/auth", func(r chi.Router) {
		r.Post("/login", authHandler.Login)
		r.Post("/refresh", authHandler.Refresh)
		r.Group(func(r chi.Router) {
			r.Use(appmw.Authorize(cfg))
			r.Get("/me", authHandler.Me)
			r.Post("/logout", authHandler.Logout)
			r.Post("/change-password", authHandler.ChangePassword)
		})
	})

	// Resto del contrato y /version bajo autenticacion/autorizacion.
	protected := chi.NewRouter()
	protected.Use(appmw.Authorize(cfg))
	protected.Get("/version", server.GetVersion)
	api.HandlerWithOptions(server, api.ChiServerOptions{BaseRouter: protected})
	r.Mount("/", protected)

	return r
}
