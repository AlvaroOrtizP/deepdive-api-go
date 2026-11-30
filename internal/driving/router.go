// Package driving monta el árbol de rutas HTTP. El contrato no usa prefijo
// /api/v1: las rutas se registran en la raíz, igual que el API Java.
package driving

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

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

	// Operaciones generadas desde api/swagger.yaml. Las no implementadas
	// heredan api.Unimplemented y devuelven 501 (D10).
	api.HandlerWithOptions(server, api.ChiServerOptions{BaseRouter: r})

	return r
}
