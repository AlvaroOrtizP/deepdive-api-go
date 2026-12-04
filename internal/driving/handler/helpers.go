package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
)

const noCache = "no-cache, no-store, max-age=0, must-revalidate"

func setCommonHeaders(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", noCache)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	setCommonHeaders(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeEmpty(w http.ResponseWriter, status int) {
	setCommonHeaders(w)
	w.WriteHeader(status)
}

func decodeJSON[T any](r *http.Request) (T, error) {
	var v T
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&v); err != nil {
		var zero T
		if errors.Is(err, io.EOF) {
			return zero, errors.New("empty body")
		}
		return zero, err
	}
	return v, nil
}

// ValidationError describe un cuerpo de peticion invalido segun el contrato.
// Se traduce a 400 con {"message": ...} (D5/Q2).
type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string { return e.Message }

var (
	errEmptyBody   = ValidationError{Message: "El cuerpo de la peticion es obligatorio."}
	errInvalidBody = ValidationError{Message: "El cuerpo de la peticion no es valido."}
)

// decodeRequired decodifica el cuerpo y comprueba que los campos required
// estan presentes y no son null. Un string vacio tambien se rechaza porque en
// el contrato los required de tipo string son no vacios (minLength/@Size) o se
// validan despues en el caso de uso. Se inspecciona el JSON crudo para no
// confundir un valor cero legitimo (por ejemplo 0 o false) con una ausencia.
func decodeRequired[T any](r *http.Request, required ...string) (T, error) {
	var zero T
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		return zero, errInvalidBody
	}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return zero, errEmptyBody
	}

	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil || fields == nil {
		return zero, errInvalidBody
	}
	for _, name := range required {
		value, ok := fields[name]
		if !ok {
			return zero, ValidationError{Message: "El campo " + name + " es obligatorio."}
		}
		text := strings.TrimSpace(string(value))
		if text == "null" || text == `""` {
			return zero, ValidationError{Message: "El campo " + name + " es obligatorio."}
		}
	}

	var v T
	if err := json.Unmarshal(raw, &v); err != nil {
		return zero, errInvalidBody
	}
	return v, nil
}

func isBlank(s *string) bool { return s == nil || strings.TrimSpace(*s) == "" }

func strOrEmpty(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
