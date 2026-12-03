// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"fmt"
	"strconv"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// FishingDayAdapter implementa el puerto driven.FishingDay.
type FishingDayAdapter struct {
	db Querier
}

var _ interface {
	FindByID(id int) (model.FishingDayModel, error)
	Save(input model.InCreateFishingDayModel, tideTable model.TideTableModel) (int, error)
	FindByFilters(zona string, page model.PageRequest) (model.Page[model.FishingDayDetailsModel], error)
	FindByYear(year int) ([]model.FishingDayDetailsModel, error)
	HasCatches(id int) (bool, error)
	DeleteByID(id int) error
} = (*FishingDayAdapter)(nil)

func NewFishingDay(db Querier) *FishingDayAdapter { return &FishingDayAdapter{db: db} }

func (a *FishingDayAdapter) FindByID(id int) (model.FishingDayModel, error) {
	var (
		fishingDayID, day, month, year, assessment, idWindguruWind *int
		beginning, end, notes, locationType                        *string
		geoID, geoIDWindguru                                       *int
		geoName, geoSite                                           *string
		geoLatitude, geoLongitude, geoZoom                         *float64
		dayTide, monthTide, yearTide, idWindguruTide               *int
	)

	err := a.db.QueryRow(ctx(), `
		SELECT fd.fishing_day_id, fd.day, fd.month, fd.year, fd.assessment,
		       fd.id_windguru_wind, fd.beginning, fd.end_time, fd.notes, fd.fishing_location_type,
		       g.id, g.id_windguru, g.name, g.site, g.latitude, g.longitude, g.zoom,
		       fd.day_tide, fd.month_tide, fd.year_tide, fd.id_windguru_tide
		FROM fishing_day fd
		LEFT JOIN geographical_location g ON g.id = fd.id_geographic
		WHERE fd.fishing_day_id = $1`, id).Scan(
		&fishingDayID, &day, &month, &year, &assessment,
		&idWindguruWind, &beginning, &end, &notes, &locationType,
		&geoID, &geoIDWindguru, &geoName, &geoSite, &geoLatitude, &geoLongitude, &geoZoom,
		&dayTide, &monthTide, &yearTide, &idWindguruTide,
	)
	if err != nil {
		return model.FishingDayModel{}, mapError(err)
	}

	m := model.FishingDayModel{
		ID:                   fishingDayID,
		Day:                  intOrZero(day),
		Month:                intOrZero(month),
		Year:                 intOrZero(year),
		Assessment:           intOrZero(assessment),
		IDWindguruWind:       idWindguruWind,
		Beginning:            removeDashes(strOrEmpty(beginning)),
		End:                  removeDashes(strOrEmpty(end)),
		Notes:                removeDashesPtr(notes),
		FishingLocationType:  strOrEmpty(locationType),
		IDGeographicLocation: intOrZero(geoID),
	}
	if geoID != nil {
		m.GeographicalLocation = &model.GeographicalLocationModel{
			ID:         geoID,
			IDWindguru: geoIDWindguru,
			Name:       removeDashes(strOrEmpty(geoName)),
			Site:       removeDashes(strOrEmpty(geoSite)),
			Latitude:   geoLatitude,
			Longitude:  geoLongitude,
			Zoom:       geoZoom,
		}
	}

	tide, err := a.findFishingDayTide(dayTide, monthTide, yearTide, idWindguruTide)
	if err != nil {
		return model.FishingDayModel{}, err
	}
	m.TideTable = tide

	catches, err := a.findFishingDayCatches(id)
	if err != nil {
		return model.FishingDayModel{}, err
	}
	m.Catches = catches
	return m, nil
}

func (a *FishingDayAdapter) findFishingDayTide(day, month, year, idWindguru *int) (*model.TideTableModel, error) {
	if day == nil || month == nil || year == nil || idWindguru == nil {
		return nil, nil
	}
	tide, err := scanTideTable(a.db.QueryRow(ctx(),
		`SELECT `+tideTableColumns+` FROM tide_table
		 WHERE day = $1 AND month = $2 AND year = $3 AND id_windguru = $4`,
		*day, *month, *year, *idWindguru))
	if err != nil {
		if err == errs.ErrNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &tide, nil
}

func (a *FishingDayAdapter) findFishingDayCatches(id int) ([]model.FishingDayCatchModel, error) {
	rows, err := a.db.Query(ctx(), `
		SELECT c.fishing_day_catch_id, c.fish_id, c.caught, f.name, c.notes, c.weight,
		       c.latitude, c.longitude, c.latitude_img, c.longitude_img,
		       c.sighting_time, c.id_geographic, g.site
		FROM fishing_day_catch c
		LEFT JOIN fish f ON f.id = c.fish_id
		LEFT JOIN geographical_location g ON g.id = c.id_geographic
		WHERE c.fishing_day_id = $1
		ORDER BY c.fishing_day_catch_id`, id)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	out := []model.FishingDayCatchModel{}
	for rows.Next() {
		var (
			catchID, fishID, geographicID *int
			caught                        *bool
			name, notes, site             *string
			sightingTime                  *string
			weight, latitude, longitude   *float64
			latitudeImg, longitudeImg     *float64
		)
		if err := rows.Scan(&catchID, &fishID, &caught, &name, &notes, &weight,
			&latitude, &longitude, &latitudeImg, &longitudeImg,
			&sightingTime, &geographicID, &site); err != nil {
			return nil, mapError(err)
		}
		m := model.FishingDayCatchModel{
			ID:                     catchID,
			FishID:                 fishID,
			Caught:                 caught,
			Name:                   removeDashesPtr(name),
			Site:                   removeDashesPtr(site),
			Notes:                  removeDashesPtr(notes),
			Weight:                 weight,
			Latitude:               latitude,
			Longitude:              longitude,
			LatitudeImg:            latitudeImg,
			LongitudeImg:           longitudeImg,
			SightingTime:           removeDashesPtr(sightingTime),
			GeographicalLocationID: geographicID,
			// El mapper de FishingDayDrivenMapper deja estos campos a null.
			IDFishingDay: nil,
			IDBait:       nil,
			BaitName:     nil,
		}
		out = append(out, m)
	}
	return out, mapError(rows.Err())
}

func (a *FishingDayAdapter) Save(input model.InCreateFishingDayModel, tideTable model.TideTableModel) (int, error) {
	var id int
	err := a.db.QueryRow(ctx(), `
		INSERT INTO fishing_day (day, month, year, beginning, end_time, notes, assessment,
			fishing_location_type, id_geographic, id_windguru_wind,
			day_tide, month_tide, year_tide, id_windguru_tide)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING fishing_day_id`,
		input.Day, input.Month, input.Year,
		removeDashes(input.Beginning), removeDashes(input.End), removeDashesPtr(input.Notes),
		input.Assessment, input.FishingLocationType,
		geoID(input.GeographicalLocation), idWindguruOf(input.GeographicalLocation),
		tideTable.Day, tideTable.Month, tideTable.Year, tideTable.IDWindguru,
	).Scan(&id)
	if err != nil {
		return 0, mapError(err)
	}
	return id, nil
}

func idWindguruOf(location *model.GeographicalLocationModel) *int {
	if location == nil {
		return nil
	}
	return location.IDWindguru
}

func (a *FishingDayAdapter) FindByFilters(zona string, page model.PageRequest) (model.Page[model.FishingDayDetailsModel], error) {
	column, err := fishingDayOrderColumn(page.SortBy)
	if err != nil {
		return model.Page[model.FishingDayDetailsModel]{}, err
	}
	direction, err := normalizeOrder(page.SortDirection)
	if err != nil {
		return model.Page[model.FishingDayDetailsModel]{}, err
	}

	where, args := siteWhere(zona)

	var total int
	if err := a.db.QueryRow(ctx(),
		`SELECT COUNT(*) FROM fishing_day fd JOIN geographical_location g ON g.id = fd.id_geographic `+where,
		args...).Scan(&total); err != nil {
		return model.Page[model.FishingDayDetailsModel]{}, mapError(err)
	}

	query := fmt.Sprintf(`
		SELECT fd.fishing_day_id, fd.day, fd.month, fd.year, fd.assessment, g.name
		FROM fishing_day fd
		JOIN geographical_location g ON g.id = fd.id_geographic
		%s
		ORDER BY %s %s, fd.fishing_day_id ASC
		LIMIT $%d OFFSET $%d`, where, column, direction, len(args)+1, len(args)+2)

	rows, err := a.db.Query(ctx(), query, append(args, page.Size, page.Page*page.Size)...)
	if err != nil {
		return model.Page[model.FishingDayDetailsModel]{}, mapError(err)
	}
	defer rows.Close()

	content, err := scanFishingDayDetails(rows)
	if err != nil {
		return model.Page[model.FishingDayDetailsModel]{}, err
	}
	return toPage(content, total, page), nil
}

func (a *FishingDayAdapter) FindByYear(year int) ([]model.FishingDayDetailsModel, error) {
	rows, err := a.db.Query(ctx(), `
		SELECT fd.fishing_day_id, fd.day, fd.month, fd.year, fd.assessment, g.name
		FROM fishing_day fd
		JOIN geographical_location g ON g.id = fd.id_geographic
		WHERE fd.year = $1
		ORDER BY fd.fishing_day_id ASC`, year)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	return scanFishingDayDetails(rows)
}

func scanFishingDayDetails(rows pgx.Rows) ([]model.FishingDayDetailsModel, error) {
	out := []model.FishingDayDetailsModel{}
	for rows.Next() {
		var id, day, month, year, assessment *int
		var siteName *string
		if err := rows.Scan(&id, &day, &month, &year, &assessment, &siteName); err != nil {
			return nil, mapError(err)
		}
		content := model.FishingDayDetailsModel{
			ID:   id,
			Date: formatDate(day, month, year),
		}
		if assessment != nil {
			content.Assessment = strPtr(strconv.Itoa(*assessment))
		}
		if siteName != nil {
			content.Site = strPtr(removeDashes(*siteName))
		}
		out = append(out, content)
	}
	if err := rows.Err(); err != nil {
		return nil, mapError(err)
	}
	return out, nil
}

func fishingDayOrderColumn(sortBy string) (string, error) {
	switch sortBy {
	case "", "id":
		return "fd.fishing_day_id", nil
	case "fecha", "date":
		return "fd.year, fd.month, fd.day", nil
	case "assessment":
		return "fd.assessment", nil
	default:
		return "", fmt.Errorf("%w: sortBy %q no soportado", errs.ErrInvalidData, sortBy)
	}
}

func (a *FishingDayAdapter) HasCatches(id int) (bool, error) {
	var exists bool
	err := a.db.QueryRow(ctx(),
		`SELECT EXISTS (SELECT 1 FROM fishing_day_catch WHERE fishing_day_id = $1)`, id).Scan(&exists)
	return exists, mapError(err)
}

func (a *FishingDayAdapter) DeleteByID(id int) error {
	tag, err := a.db.Exec(ctx(), `DELETE FROM fishing_day WHERE fishing_day_id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}
