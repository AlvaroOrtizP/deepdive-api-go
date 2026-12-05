package driving

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deepdive-api/internal/config"
	"deepdive-api/internal/driving/handler"
)

func newTestRouter() http.Handler {
	return NewRouter(&config.Config{}, handler.NewServer(), nil)
}

func TestRutasEsqueleto(t *testing.T) {
	router := newTestRouter()

	cases := []struct {
		name   string
		path   string
		status int
	}{
		{name: "health", path: "/health", status: http.StatusOK},
		{name: "version", path: "/version", status: http.StatusOK},
		{name: "gestor unimplemented", path: "/gestor/", status: http.StatusNotImplemented},
		{name: "sin prefijo api v1", path: "/api/v1/health", status: http.StatusNotFound},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Errorf("status: got %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestHealthNoTieneCuerpo(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)

	if rec.Body.Len() != 0 {
		t.Errorf("/health debe responder sin cuerpo, got %q", rec.Body.String())
	}
	if got := rec.Header().Get("Cache-Control"); got == "" {
		t.Error("/health debe enviar Cache-Control")
	}
}

func TestVersionDevuelveJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/version", nil)
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("content-type: got %q", ct)
	}
	if strings.TrimSpace(rec.Body.String()) != "\"1.0.2\"" {
		t.Fatalf("body: got %q", rec.Body.String())
	}
}

func TestApiDocsEmbebido(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/v3/api-docs", nil)
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status: got %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/yaml") {
		t.Fatalf("content-type: got %q", ct)
	}
	if !strings.Contains(rec.Body.String(), "openapi: 3.0.3") {
		t.Fatal("/v3/api-docs debe servir el YAML embebido")
	}
}

func TestContratoNoUsaPrefijoApiV1(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("/api/v1/health: got %d, want 404", rec.Code)
	}
}
