// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"fmt"
	"strings"
	"time"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// WindConditionsAdapter implementa el puerto driven.WindConditionsDatasource.
type WindConditionsAdapter struct {
	db Querier
}

var _ interface {
	GetDeepDiveDataByDays(input model.GetDataWeekRequestModel, onlyImpares bool) (model.Page[model.WindConditionsModel], error)
} = (*WindConditionsAdapter)(nil)

func NewWindConditions(db Querier) *WindConditionsAdapter { return &WindConditionsAdapter{db: db} }

const windConditionsColumns = `year, day_of_year, time_of_day, id_windguru, day, month, wind,
	wind_direction, wind_direction_nm, gusts_of_wind, wave_height, wave_period,
	wave_direction, wave_direction_nm, earth_temperature, water_temperature,
	condition_code, condition_description`

func (a *WindConditionsAdapter) GetDeepDiveDataByDays(input model.GetDataWeekRequestModel, onlyImpares bool) (model.Page[model.WindConditionsModel], error) {
	if input.FromYear == nil || input.FromMonth == nil || input.FromDay == nil ||
		input.ToYear == nil || input.ToMonth == nil || input.ToDay == nil || input.IDWindguru == nil {
		return model.Page[model.WindConditionsModel]{}, errs.ErrInvalidWindData
	}

	page, size := 0, 10
	if input.Page != nil {
		page = *input.Page
	}
	if input.Size != nil {
		size = *input.Size
	}

	where, args := windConditionsWhere(input, onlyImpares)

	var total int
	if err := a.db.QueryRow(ctx(), `SELECT COUNT(*) FROM wind_conditions WHERE `+where, args...).Scan(&total); err != nil {
		return model.Page[model.WindConditionsModel]{}, mapError(err)
	}

	query := fmt.Sprintf(`SELECT %s FROM wind_conditions WHERE %s
		ORDER BY year ASC, day_of_year ASC, time_of_day ASC
		LIMIT $%d OFFSET $%d`, windConditionsColumns, where, len(args)+1, len(args)+2)
	rows, err := a.db.Query(ctx(), query, append(args, size, page*size)...)
	if err != nil {
		return model.Page[model.WindConditionsModel]{}, mapError(err)
	}
	defer rows.Close()

	content := []model.WindConditionsModel{}
	for rows.Next() {
		var m model.WindConditionsModel
		var year, dayOfYear, timeOfDay, idWindguru *int
		var day, month, wind, wavePeriod, waveDirection, earthTemperature, waterTemperature, codeCondition *int
		var windDirection *float64
		var windDirectionNM, waveDirectionNM, conditionDescription *string
		var gustsOfWind, waveHeight *float64

		if err := rows.Scan(&year, &dayOfYear, &timeOfDay, &idWindguru, &day, &month, &wind,
			&windDirection, &windDirectionNM, &gustsOfWind, &waveHeight, &wavePeriod,
			&waveDirection, &waveDirectionNM, &earthTemperature, &waterTemperature,
			&codeCondition, &conditionDescription); err != nil {
			return model.Page[model.WindConditionsModel]{}, mapError(err)
		}

		m.Year = year
		m.DayOfYear = dayOfYear
		m.Time = timeOfDay
		m.IDWindguru = idWindguru
		m.Day = day
		m.Month = month
		m.Wind = wind
		m.WindDirection = windDirection
		m.WindDirectionNM = windDirectionNM
		m.GustsOfWind = floatOrZero(gustsOfWind)
		m.WaveHeight = floatOrZero(waveHeight)
		m.WavePeriod = wavePeriod
		m.WaveDirection = waveDirection
		m.WaveDirectionNM = waveDirectionNM
		m.EarthTemperature = earthTemperature
		m.WaterTemperature = waterTemperature
		m.CodeCondition = codeCondition
		m.ConditionDescription = conditionDescription
		content = append(content, m)
	}
	if err := rows.Err(); err != nil {
		return model.Page[model.WindConditionsModel]{}, mapError(err)
	}

	request := model.PageRequest{Page: page, Size: size}
	return toPage(content, total, request), nil
}

func windConditionsWhere(input model.GetDataWeekRequestModel, onlyImpares bool) (string, []any) {
	fromDoy := dayOfYear(*input.FromYear, *input.FromMonth, *input.FromDay)
	toDoy := dayOfYear(*input.ToYear, *input.ToMonth, *input.ToDay)

	var conditions []string
	args := []any{*input.IDWindguru}
	conditions = append(conditions, "id_windguru = $1")

	if *input.FromYear == *input.ToYear {
		args = append(args, *input.FromYear, fromDoy, toDoy)
		conditions = append(conditions, fmt.Sprintf("year = $%d AND day_of_year BETWEEN $%d AND $%d",
			len(args)-2, len(args)-1, len(args)))
	} else {
		args = append(args, *input.FromYear, fromDoy, *input.ToYear, toDoy)
		conditions = append(conditions, fmt.Sprintf(
			"((year = $%d AND day_of_year >= $%d) OR (year = $%d AND day_of_year <= $%d))",
			len(args)-3, len(args)-2, len(args)-1, len(args)))
	}

	if onlyImpares {
		conditions = append(conditions, "mod(time_of_day, 2) = 1")
	}
	return strings.Join(conditions, " AND "), args
}

func dayOfYear(year, month, day int) int {
	return time.Date(year, time.Month(month), day, 0, 0, 0, 0, time.UTC).YearDay()
}

func floatOrZero(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}
