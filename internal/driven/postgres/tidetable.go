// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/model"
)

// TideTableAdapter implementa el puerto driven.TideTable.
type TideTableAdapter struct {
	db Querier
}

var _ interface {
	FindByID(id model.TideTableIDModel) (model.TideTableModel, error)
} = (*TideTableAdapter)(nil)

func NewTideTable(db Querier) *TideTableAdapter { return &TideTableAdapter{db: db} }

const tideTableColumns = `day, month, year, id_windguru, moon_phase, coefficient0h, coefficient12h,
	morning_high_tide_time, morning_high_tide_height,
	afternoon_high_tide_time, afternoon_high_tide_height,
	morning_low_tide_time, morning_low_tide_height,
	afternoon_low_tide_time, afternoon_low_tide_height`

func scanTideTable(row pgx.Row) (model.TideTableModel, error) {
	var m model.TideTableModel
	var day, month, year, idWindguru, moonPhase, coefficient0h, coefficient12h *int
	var morningHighTime, morningHighHeight, afternoonHighTime, afternoonHighHeight *string
	var morningLowTime, morningLowHeight, afternoonLowTime, afternoonLowHeight *string

	if err := row.Scan(&day, &month, &year, &idWindguru, &moonPhase, &coefficient0h, &coefficient12h,
		&morningHighTime, &morningHighHeight, &afternoonHighTime, &afternoonHighHeight,
		&morningLowTime, &morningLowHeight, &afternoonLowTime, &afternoonLowHeight); err != nil {
		return m, mapError(err)
	}

	m.Day = day
	m.Month = month
	m.Year = year
	m.IDWindguru = idWindguru
	m.MoonPhase = moonPhase
	m.Coefficient0H = coefficient0h
	m.Coefficient12H = coefficient12h
	m.MorningHighTideTime = morningHighTime
	m.MorningHighTideHeight = morningHighHeight
	m.AfternoonHighTideTime = afternoonHighTime
	m.AfternoonHighTideHeight = afternoonHighHeight
	m.MorningLowTideTime = morningLowTime
	m.MorningLowTideHeight = morningLowHeight
	m.AfternoonLowTideTime = afternoonLowTime
	m.AfternoonLowTideHeight = afternoonLowHeight
	return m, nil
}

func (a *TideTableAdapter) FindByID(id model.TideTableIDModel) (model.TideTableModel, error) {
	return scanTideTable(a.db.QueryRow(ctx(),
		`SELECT `+tideTableColumns+` FROM tide_table
		 WHERE day = $1 AND month = $2 AND year = $3 AND id_windguru = $4`,
		id.Day, id.Month, id.Year, id.IDWindguru))
}
