package validator

import (
	"errors"
	"testing"

	"deepdive-api/internal/application/domain/errs"
)

func TestValidateTimeMessages(t *testing.T) {
	cases := []struct {
		value  string
		reason string
	}{
		{"", "La hora no puede ser nula o vacía."},
		{"   ", "La hora no puede ser nula o vacía."},
		{"12:3", "El formato de hora debe ser HH:MM."},
		{"24:00", "La hora debe estar entre 00 y 23."},
		{"12:60", "Los minutos deben estar entre 00 y 59."},
	}

	for _, tc := range cases {
		t.Run(tc.value, func(t *testing.T) {
			err := ValidateTime(tc.value)
			var timeErr *InvalidTimeError
			if !errors.As(err, &timeErr) {
				t.Fatalf("ValidateTime(%q) = %v, quiere *InvalidTimeError", tc.value, err)
			}
			if timeErr.Error() != tc.reason {
				t.Fatalf("Error() = %q, quiere %q", timeErr.Error(), tc.reason)
			}
			if !errors.Is(err, errs.ErrInvalidTime) {
				t.Fatal("el error debe clasificarse como ErrInvalidTime")
			}
		})
	}
}

func TestValidateTime(t *testing.T) {
	valid := []string{"0:00", "00:00", "7:05", "07:05", "12:34", "23:59"}
	for _, value := range valid {
		t.Run("valid_"+value, func(t *testing.T) {
			if err := ValidateTime(value); err != nil {
				t.Fatalf("ValidateTime(%q) = %v, quiere nil", value, err)
			}
			if !IsValidTime(value) {
				t.Fatalf("IsValidTime(%q) = false, quiere true", value)
			}
		})
	}

	invalid := []string{
		"", "1", "1:0", "1:000", "10:1", "001:00", "24:00", "23:60",
		"12:5", "-1:00", "12:00 ", " 12:00", "12:00:00", "aa:bb",
	}
	for _, value := range invalid {
		t.Run("invalid_"+value, func(t *testing.T) {
			err := ValidateTime(value)
			if !errors.Is(err, errs.ErrInvalidTime) {
				t.Fatalf("ValidateTime(%q) = %v, quiere ErrInvalidTime", value, err)
			}
			if IsValidTime(value) {
				t.Fatalf("IsValidTime(%q) = true, quiere false", value)
			}
		})
	}
}
