// Package driving monta el árbol de rutas HTTP. El contrato no usa prefijo
// /api/v1: las rutas se registran en la raíz, igual que el API Java.
package driving

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	apiembed "deepdive-api/api"
	"deepdive-api/internal/api"
	"deepdive-api/internal/config"
	"deepdive-api/internal/driving/handler"
)

// NewRouter monta el contrato completo y añade /version, que existe en Java
// pero no en el swagger. /health sí está en el contrato y lo sirve el handler.
func NewRouter(_ *config.Config, server *handler.Server) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)

	// Ruta extra del API Java, fuera del contrato congelado.
	r.Get("/version", server.GetVersion)

	// Documentación OpenAPI embebida (solo lectura).
	r.Get("/v3/api-docs", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Cache-Control", "no-cache, no-store, max-age=0, must-revalidate")
		w.Header().Set("Content-Type", "application/yaml")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(apiembed.SwaggerYAML)
	})

	// Operaciones generadas desde api/swagger.yaml.
	api.HandlerWithOptions(server, api.ChiServerOptions{BaseRouter: r})

	return r
}
