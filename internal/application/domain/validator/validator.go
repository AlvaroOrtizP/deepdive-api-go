// Package validator porta la validación de hora del Validator de Java.
package validator

import (
	"regexp"
	"strconv"
	"strings"

	"deepdive-api/internal/application/domain/errs"
)

var timePattern = regexp.MustCompile(`^\d{1,2}:\d{2}$`)

// InvalidTimeError conserva el mensaje literal de InvalidTimeFormatException.
// Sigue clasificándose como errs.ErrInvalidTime mediante errors.Is.
type InvalidTimeError struct {
	Reason string
}

func (e *InvalidTimeError) Error() string {
	return e.Reason
}

// Unwrap permite clasificar el error con errors.Is(err, errs.ErrInvalidTime).
func (e *InvalidTimeError) Unwrap() error {
	return errs.ErrInvalidTime
}

// ValidateTime comprueba HH:MM con una o dos cifras de hora, hora 0..23 y
// minuto 0..59. Devuelve errs.ErrInvalidTime cuando no es válida.
func ValidateTime(value string) error {
	if strings.TrimSpace(value) == "" {
		return &InvalidTimeError{Reason: "La hora no puede ser nula o vacía."}
	}
	if !timePattern.MatchString(value) {
		return &InvalidTimeError{Reason: "El formato de hora debe ser HH:MM."}
	}

	parts := strings.Split(value, ":")
	hour, err := strconv.Atoi(parts[0])
	if err != nil || hour > 23 {
		return &InvalidTimeError{Reason: "La hora debe estar entre 00 y 23."}
	}

	minute, err := strconv.Atoi(parts[1])
	if err != nil || minute > 59 {
		return &InvalidTimeError{Reason: "Los minutos deben estar entre 00 y 59."}
	}

	return nil
}

// IsValidTime es la versión booleana de ValidateTime.
func IsValidTime(value string) bool {
	return ValidateTime(value) == nil
}
