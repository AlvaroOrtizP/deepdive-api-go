// Package apierr centraliza la traducción de errores a respuestas HTTP.
// Es el equivalente Go del GlobalExceptionHandler de Spring.
package apierr

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"deepdive-api/internal/application/domain/errs"
)

type messageBody struct {
	Message string `json:"message"`
}

// Write traduce un error de dominio a la respuesta HTTP definida en el plan.
// Los errores de validación y not found van sin cuerpo; el resto exponen message.
func Write(w http.ResponseWriter, err error) {
	if err == nil {
		NoContent(w)
		return
	}

	var inUse *errs.ErrInUse
	switch {
	case errors.Is(err, errs.ErrNotFound):
		NotFound(w)
	case errors.Is(err, errs.ErrInvalidWindData),
		errors.Is(err, errs.ErrInvalidFishing),
		errors.Is(err, errs.ErrInvalidTime):
		BadRequest(w, "")
	case errors.Is(err, errs.ErrInvalidData):
		BadRequest(w, err.Error())
	case errors.Is(err, errs.ErrDuplicateFish):
		NotFound(w, err.Error())
	case errors.As(err, &inUse):
		Conflict(w, err.Error())
	case errors.Is(err, errs.ErrDuplicateKey), errors.Is(err, errs.ErrIntegrity):
		Conflict(w, err.Error())
	case errors.Is(err, errs.ErrTooLarge):
		writeJSON(w, http.StatusRequestEntityTooLarge, err.Error())
	default:
		writeJSON(w, http.StatusInternalServerError, "Error del servidor")
	}
}

// BadRequest escribe 400. Sin message deja el cuerpo vacío, como los handlers
// de Java para InvalidTimeFormatException e InvalidDiveDayDataException.
func BadRequest(w http.ResponseWriter, message string) {
	if message == "" {
		w.Header().Set("Cache-Control", noCache)
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	writeJSON(w, http.StatusBadRequest, message)
}

// NotFound escribe 404 sin cuerpo o con {"message"} si se aporta un mensaje.
func NotFound(w http.ResponseWriter, message ...string) {
	if len(message) == 0 || message[0] == "" {
		w.Header().Set("Cache-Control", noCache)
		w.WriteHeader(http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusNotFound, message[0])
}

// Conflict escribe 409 con {"message"}.
func Conflict(w http.ResponseWriter, message string) {
	writeJSON(w, http.StatusConflict, message)
}

// Plain escribe una respuesta text/plain con el estado y el cuerpo indicados.
func Plain(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Cache-Control", noCache)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// NoContent escribe una respuesta 204 sin cuerpo.
func NoContent(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", noCache)
	w.WriteHeader(http.StatusNoContent)
}

const noCache = "no-cache, no-store, max-age=0, must-revalidate"

func writeJSON(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Cache-Control", noCache)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(messageBody{Message: message})
}
