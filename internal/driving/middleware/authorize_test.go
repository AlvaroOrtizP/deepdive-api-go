package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"deepdive-api/internal/config"
)

func enabledConfig() *config.Config {
	return &config.Config{Security: config.SecurityConfig{Enabled: true}}
}

func requestWithPrincipal(method, path string, roles ...string) *http.Request {
	req := httptest.NewRequest(method, path, nil)
	return req.WithContext(WithPrincipal(req.Context(), &Principal{Username: "alice", Roles: roles}))
}

func TestAuthorizeMatrizdeSeguridad(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	cases := []struct {
		name   string
		method string
		path   string
		roles  []string
		status int
	}{
		{name: "get configuration user", method: http.MethodGet, path: "/configuration", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "get version user", method: http.MethodGet, path: "/version", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "get me user", method: http.MethodGet, path: "/auth/me", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "post fish user", method: http.MethodPost, path: "/fish", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "put fish user", method: http.MethodPut, path: "/fish", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "post fishing user", method: http.MethodPost, path: "/fishing", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "delete dailyDiving user", method: http.MethodDelete, path: "/dailyDiving/1", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "post logout user", method: http.MethodPost, path: "/auth/logout", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "post change password user", method: http.MethodPost, path: "/auth/change-password", roles: []string{"ROLE_USER"}, status: http.StatusNoContent},
		{name: "post configuration user", method: http.MethodPost, path: "/configuration", roles: []string{"ROLE_USER"}, status: http.StatusForbidden},
		{name: "delete configuration user", method: http.MethodDelete, path: "/configuration/1", roles: []string{"ROLE_USER"}, status: http.StatusForbidden},
		{name: "post configuration admin", method: http.MethodPost, path: "/configuration", roles: []string{"ROLE_ADMIN"}, status: http.StatusNoContent},
		{name: "post fishingDay user", method: http.MethodPost, path: "/fishingDay", roles: []string{"ROLE_USER"}, status: http.StatusForbidden},
		{name: "post geographicalLocation user", method: http.MethodPost, path: "/geographicalLocation", roles: []string{"ROLE_USER"}, status: http.StatusForbidden},
		{name: "post windwu user", method: http.MethodPost, path: "/windwu/data/week", roles: []string{"ROLE_USER"}, status: http.StatusForbidden},
		{name: "post upload user", method: http.MethodPost, path: "/api/images/upload", roles: []string{"ROLE_USER"}, status: http.StatusForbidden},
		{name: "options anonymous", method: http.MethodOptions, path: "/configuration", roles: nil, status: http.StatusNoContent},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			handler := Authorize(enabledConfig())(next)
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, requestWithPrincipal(tc.method, tc.path, tc.roles...))

			if rec.Code != tc.status {
				t.Fatalf("status got %d, want %d", rec.Code, tc.status)
			}
		})
	}
}

func TestAuthorizeSinAutenticacionDevuelve403Vacio(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("next must not be called")
	})

	rec := httptest.NewRecorder()
	Authorize(enabledConfig())(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/version", nil))

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status got %d, want 403", rec.Code)
	}
	if rec.Body.Len() != 0 {
		t.Fatalf("body got %q, want empty", rec.Body.String())
	}
	if rec.Header().Get("Cache-Control") == "" {
		t.Fatal("403 must include Cache-Control")
	}
}

func TestAuthorizeDeshabilitadoPermiteTodo(t *testing.T) {
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	rec := httptest.NewRecorder()
	Authorize(&config.Config{})(next).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/configuration", nil))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("status got %d, want 204", rec.Code)
	}
}
