package postgres

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func TestMapError(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		if err := mapError(nil); err != nil {
			t.Fatalf("se esperaba nil, se obtuvo %v", err)
		}
	})

	t.Run("sin filas", func(t *testing.T) {
		if err := mapError(pgx.ErrNoRows); !errors.Is(err, errs.ErrNotFound) {
			t.Fatalf("se esperaba ErrNotFound, se obtuvo %v", err)
		}
	})

	t.Run("pez duplicado", func(t *testing.T) {
		err := mapError(&pgconn.PgError{Code: "23505", ConstraintName: "uk_fish_name_site"})
		if !errors.Is(err, errs.ErrDuplicateFish) {
			t.Fatalf("se esperaba ErrDuplicateFish, se obtuvo %v", err)
		}
	})

	t.Run("clave unica distinta", func(t *testing.T) {
		err := mapError(&pgconn.PgError{Code: "23505", ConstraintName: "otra"})
		if !errors.Is(err, errs.ErrIntegrity) {
			t.Fatalf("se esperaba ErrIntegrity, se obtuvo %v", err)
		}
	})

	t.Run("not null", func(t *testing.T) {
		if err := mapError(&pgconn.PgError{Code: "23502"}); !errors.Is(err, errs.ErrIntegrity) {
			t.Fatalf("se esperaba ErrIntegrity, se obtuvo %v", err)
		}
	})

	t.Run("clave foranea", func(t *testing.T) {
		if err := mapError(&pgconn.PgError{Code: "23503"}); !errors.Is(err, errs.ErrIntegrity) {
			t.Fatalf("se esperaba ErrIntegrity, se obtuvo %v", err)
		}
	})

	t.Run("check", func(t *testing.T) {
		if err := mapError(&pgconn.PgError{Code: "23514"}); !errors.Is(err, errs.ErrIntegrity) {
			t.Fatalf("se esperaba ErrIntegrity, se obtuvo %v", err)
		}
	})

	t.Run("resto de clase 23", func(t *testing.T) {
		if err := mapError(&pgconn.PgError{Code: "23000"}); !errors.Is(err, errs.ErrIntegrity) {
			t.Fatalf("se esperaba ErrIntegrity, se obtuvo %v", err)
		}
	})

	t.Run("texto invalido", func(t *testing.T) {
		if err := mapError(&pgconn.PgError{Code: "22P02"}); !errors.Is(err, errs.ErrInvalidData) {
			t.Fatalf("se esperaba ErrInvalidData, se obtuvo %v", err)
		}
	})

	t.Run("error desconocido", func(t *testing.T) {
		base := errors.New("boom")
		if err := mapError(base); !errors.Is(err, base) {
			t.Fatalf("se esperaba el error original, se obtuvo %v", err)
		}
	})
}

func TestFormatDate(t *testing.T) {
	day, month, year := 15, 6, 2099

	got := formatDate(&day, &month, &year)
	if got == nil || *got != "15/6/2099" {
		t.Fatalf("fecha inesperada: %v", got)
	}

	got = formatDate(nil, &month, &year)
	if got == nil || *got != "null/6/2099" {
		t.Fatalf("fecha inesperada: %v", got)
	}

	got = formatDate(nil, nil, nil)
	if got == nil || *got != "null/null/null" {
		t.Fatalf("fecha inesperada: %v", got)
	}
}

func TestNormalizeOrder(t *testing.T) {
	cases := map[string]string{
		"":      "ASC",
		"asc":   "ASC",
		" ASC ": "ASC",
		"desc":  "DESC",
		"DESC":  "DESC",
	}
	for input, want := range cases {
		got, err := normalizeOrder(input)
		if err != nil {
			t.Fatalf("%q: error inesperado %v", input, err)
		}
		if got != want {
			t.Fatalf("%q: se esperaba %q, se obtuvo %q", input, want, got)
		}
	}

	if _, err := normalizeOrder("invalido"); !errors.Is(err, errs.ErrInvalidData) {
		t.Fatalf("se esperaba ErrInvalidData, se obtuvo %v", err)
	}
}

func TestToPage(t *testing.T) {
	rows := []int{1, 2}

	page := toPage(rows, 25, model.PageRequest{Page: 1, Size: 10})
	if page.TotalElements != 25 || page.TotalPages != 3 || page.Number != 1 || page.Size != 10 {
		t.Fatalf("pagina inesperada: %+v", page)
	}

	empty := toPage([]int{}, 0, model.PageRequest{Page: 0, Size: 10})
	if empty.TotalPages != 1 {
		t.Fatalf("totalPages inesperado: %d", empty.TotalPages)
	}

	noSize := toPage(rows, 2, model.PageRequest{Page: 0, Size: 0})
	if noSize.TotalPages != 1 {
		t.Fatalf("totalPages inesperado: %d", noSize.TotalPages)
	}
}
