package handler

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"
)

type requiredBody struct {
	Count int    `json:"count"`
	Flag  bool   `json:"flag"`
	Name  string `json:"name"`
}

func decodeRequiredBody(t *testing.T, body string, required ...string) (requiredBody, error) {
	t.Helper()
	req := httptest.NewRequest("POST", "/", strings.NewReader(body))
	if body == "" {
		req.Body = io.NopCloser(strings.NewReader(""))
	}
	return decodeRequired[requiredBody](req, required...)
}

func TestDecodeRequired(t *testing.T) {
	required := []string{"count", "flag", "name"}

	t.Run("zero values present are valid", func(t *testing.T) {
		got, err := decodeRequiredBody(t, `{"count":0,"flag":false,"name":"x"}`, required...)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Count != 0 || got.Flag || got.Name != "x" {
			t.Fatalf("decoded value: %+v", got)
		}
	})

	t.Run("missing field", func(t *testing.T) {
		_, err := decodeRequiredBody(t, `{"flag":true,"name":"x"}`, required...)
		assertValidationMessage(t, err, "count")
	})

	t.Run("null field", func(t *testing.T) {
		_, err := decodeRequiredBody(t, `{"count":1,"flag":null,"name":"x"}`, required...)
		assertValidationMessage(t, err, "flag")
	})

	t.Run("empty string field", func(t *testing.T) {
		_, err := decodeRequiredBody(t, `{"count":1,"flag":true,"name":""}`, required...)
		assertValidationMessage(t, err, "name")
	})

	t.Run("empty body", func(t *testing.T) {
		_, err := decodeRequiredBody(t, "", required...)
		if err != errEmptyBody {
			t.Fatalf("got %v, want errEmptyBody", err)
		}
	})

	t.Run("malformed body", func(t *testing.T) {
		_, err := decodeRequiredBody(t, `{`, required...)
		if err != errInvalidBody {
			t.Fatalf("got %v, want errInvalidBody", err)
		}
	})
}

func assertValidationMessage(t *testing.T, err error, field string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected validation error")
	}
	want := "El campo " + field + " es obligatorio."
	if err.Error() != want {
		t.Fatalf("got %q, want %q", err.Error(), want)
	}
}
