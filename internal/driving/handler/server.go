// Package handler implementa la interfaz de servidor generada desde el
// contrato OpenAPI. Es el equivalente Go de los @RestController de Spring.
package handler

import (
	"net/http"

	"deepdive-api/internal/api"
)

const version = "1.0.2"

const noCache = "no-cache, no-store, max-age=0, must-revalidate"

// Server implementa api.ServerInterface. Incrusta api.Unimplemented para que
// las operaciones aún no portadas respondan 501 (decisión D10 del plan).
type Server struct {
	api.Unimplemented
}

var _ api.ServerInterface = (*Server)(nil)

// NewServer construye el servidor HTTP con sus dependencias.Las dependencias
// de dominio se añadirán en fases posteriores.
func NewServer() *Server {
	return &Server{}
}

// HealthCheck responde 200 sin cuerpo, igual que el baseline Java.
func (s *Server) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", noCache)
	w.WriteHeader(http.StatusOK)
}

// GetVersion responde el texto de versión. No está en el contrato congelado:
// es una de las 6 rutas añadidas por el API Java fuera del swagger.
func (s *Server) GetVersion(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", noCache)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte(version))
}
