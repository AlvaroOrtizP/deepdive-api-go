package driving

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"deepdive-api/internal/config"
	"deepdive-api/internal/driving/handler"
)

func newTestRouter() http.Handler {
	return NewRouter(&config.Config{}, handler.NewServer())
}

func TestRutasEsqueleto(t *testing.T) {
	router := newTestRouter()

	cases := []struct {
		path   string
		status int
		body   string
	}{
		{path: "/health", status: http.StatusOK, body: ""},
		{path: "/version", status: http.StatusOK, body: "1.0.2"},
		{path: "/gestor/", status: http.StatusNotImplemented, body: ""},
		{path: "/api/v1/health", status: http.StatusNotFound, body: ""},
	}

	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, tc.path, nil)
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tc.status {
				t.Errorf("status: got %d, want %d", rec.Code, tc.status)
			}
			if tc.path != "/version" && tc.path != "/api/v1/health" && rec.Body.Len() != 0 {
				t.Errorf("body esperado vacío, got %q", rec.Body.String())
			}
			if tc.path == "/version" && rec.Body.String() != tc.body {
				t.Errorf("body: got %q, want %q", rec.Body.String(), tc.body)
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

func TestContratoNoUsaPrefijoApiV1(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	newTestRouter().ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("/api/v1/health: got %d, want 404", rec.Code)
	}
}
