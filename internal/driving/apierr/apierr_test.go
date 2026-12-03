package apierr

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"deepdive-api/internal/application/domain/errs"
)

func TestWrite(t *testing.T) {
	cases := []struct {
		name        string
		err         error
		status      int
		body        string
		wantJSON    bool
		contentType string
	}{
		{name: "nil", err: nil, status: http.StatusNoContent, body: ""},
		{name: "not found", err: errs.ErrNotFound, status: http.StatusNotFound, body: ""},
		{name: "invalid wind", err: errs.ErrInvalidWindData, status: http.StatusBadRequest, body: ""},
		{name: "invalid fishing", err: errs.ErrInvalidFishing, status: http.StatusBadRequest, body: ""},
		{name: "invalid time", err: errs.ErrInvalidTime, status: http.StatusBadRequest, body: ""},
		{
			name:     "invalid data",
			err:      errs.ErrInvalidData,
			status:   http.StatusBadRequest,
			body:     errs.ErrInvalidData.Error(),
			wantJSON: true,
		},
		{
			name:     "duplicate fish",
			err:      errs.NewDuplicateFish("Lubina", "RIA"),
			status:   http.StatusNotFound,
			body:     "Ya existe un pez con el nombre 'Lubina' en el sitio 'RIA'",
			wantJSON: true,
		},
		{
			name:     "dive day in use",
			err:      errs.NewInUse(errs.ResourceDiveDay, 12),
			status:   http.StatusConflict,
			body:     "No se puede eliminar el dia de buceo con id 12 porque tiene pescas asociadas.",
			wantJSON: true,
		},
		{
			name:     "fishing day in use",
			err:      errs.NewInUse(errs.ResourceFishingDay, 34),
			status:   http.StatusConflict,
			body:     "No se puede eliminar el dia de pesca con id 34 porque tiene capturas asociadas.",
			wantJSON: true,
		},
		{
			name:     "configuration in use",
			err:      errs.NewInUse(errs.ResourceConfiguration, 56),
			status:   http.StatusConflict,
			body:     "No se puede eliminar la configuracion con id 56 porque tiene registros de inmersion o pesca asociados.",
			wantJSON: true,
		},
		{
			name:     "duplicate key",
			err:      errs.ErrDuplicateKey,
			status:   http.StatusConflict,
			body:     errs.ErrDuplicateKey.Error(),
			wantJSON: true,
		},
		{
			name:     "integrity",
			err:      errs.ErrIntegrity,
			status:   http.StatusConflict,
			body:     errs.ErrIntegrity.Error(),
			wantJSON: true,
		},
		{
			name:     "too large",
			err:      errs.ErrTooLarge,
			status:   http.StatusRequestEntityTooLarge,
			body:     errs.ErrTooLarge.Error(),
			wantJSON: true,
		},
		{
			name:     "unknown",
			err:      errors.New("boom"),
			status:   http.StatusInternalServerError,
			body:     "Error del servidor",
			wantJSON: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			Write(recorder, tc.err)

			if recorder.Code != tc.status {
				t.Fatalf("status = %d, quiere %d", recorder.Code, tc.status)
			}

			body := strings.TrimSpace(recorder.Body.String())
			if !tc.wantJSON {
				if body != tc.body {
					t.Fatalf("body = %q, quiere %q", body, tc.body)
				}
				return
			}

			if got := recorder.Header().Get("Content-Type"); got != "application/json" {
				t.Fatalf("Content-Type = %q, quiere application/json", got)
			}

			var decoded messageBody
			if err := json.Unmarshal([]byte(body), &decoded); err != nil {
				t.Fatalf("body no es JSON: %q: %v", body, err)
			}
			if decoded.Message != tc.body {
				t.Fatalf("message = %q, quiere %q", decoded.Message, tc.body)
			}
		})
	}
}

func TestPlainAndNoContent(t *testing.T) {
	recorder := httptest.NewRecorder()
	Plain(recorder, http.StatusOK, "1.0.2")
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, quiere 200", recorder.Code)
	}
	if got := recorder.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if recorder.Body.String() != "1.0.2" {
		t.Fatalf("body = %q, quiere 1.0.2", recorder.Body.String())
	}

	recorder = httptest.NewRecorder()
	NoContent(recorder)
	if recorder.Code != http.StatusNoContent || recorder.Body.Len() != 0 {
		t.Fatalf("NoContent = %d/%q, quiere 204/vacío", recorder.Code, recorder.Body.String())
	}
}
