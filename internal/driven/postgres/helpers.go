// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"context"
	"math"
	"strconv"
	"strings"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func ctx() context.Context {
	return context.Background()
}

func strOrEmpty(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func strPtr(s string) *string {
	if s == "" {
		return nil
	}
	// keep empty strings as nil? Java usually uses null; but in our domain strings are often strings with values.
	// For display values from DB that are empty, keep as is. But better return pointer to s.
	return &s
}

func intOrZero(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func intPtr(v int) *int {
	return &v
}

func float64Ptr(v float64) *float64 {
	return &v
}

func boolPtr(v bool) *bool {
	return &v
}

func toPage[T any](rows []T, total int, page model.PageRequest) model.Page[T] {
	size := page.Size
	if size <= 0 {
		return model.Page[T]{Content: rows, Number: page.Page, Size: size, TotalElements: total, TotalPages: 1}
	}
	totalPages := int(math.Ceil(float64(total) / float64(size)))
	if totalPages < 1 {
		totalPages = 1
	}
	return model.Page[T]{Content: rows, Number: page.Page, Size: size, TotalElements: total, TotalPages: totalPages}
}

func removeDashes(s string) string {
	return strings.ReplaceAll(s, "-", " ")
}

// formatDate replica String.format("%s/%s/%s", day, month, year) de Java:
// los valores null se renderizan literalmente como "null".
func formatDate(day, month, year *int) *string {
	s := formatDatePart(day) + "/" + formatDatePart(month) + "/" + formatDatePart(year)
	return &s
}

func formatDatePart(v *int) string {
	if v == nil {
		return "null"
	}
	return strconv.Itoa(*v)
}

func normalizeOrder(direction string) (string, error) {
	d := strings.ToUpper(strings.TrimSpace(direction))
	if d == "" || d == "ASC" {
		return "ASC", nil
	}
	if d == "DESC" {
		return "DESC", nil
	}
	return "", errs.ErrInvalidData
}
