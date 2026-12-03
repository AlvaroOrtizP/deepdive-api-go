// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// DiveDayAdapter implementa el puerto driven.DiveDay.
type DiveDayAdapter struct {
	db Querier
}

var _ interface {
	FindByID(id int) (model.DiveDayModel, error)
	Save(input model.InCreateDailyDivingModel, tideTable model.TideTableModel) (int, error)
	Update(input model.InUpdateDailyDivingModel, tideTable model.TideTableModel) (int, error)
	FindByFilters(zona string, page model.PageRequest) (model.Page[model.DiveDayDetailsModel], error)
	FindByYear(year int) ([]model.DiveDayDetailsModel, error)
	HasFishingRecords(id int) (bool, error)
	DeleteByID(id int) error
} = (*DiveDayAdapter)(nil)

func NewDiveDay(db Querier) *DiveDayAdapter { return &DiveDayAdapter{db: db} }

func (a *DiveDayAdapter) FindByID(id int) (model.DiveDayModel, error) {
	var (
		diveDayID, day, month, year, assessment, idWindguru              *int
		jellyfish, visibility, seaBackground, fishGrass, presencePlastic *int
		beginning, end, notes                                            *string
		geoID, geoIDWindguru                                             *int
		geoName, geoSite                                                 *string
		geoLatitude, geoLongitude, geoZoom                               *float64
	)

	err := a.db.QueryRow(ctx(), `
		SELECT d.dive_day_id, d.day, d.month, d.year, d.assessment, d.id_windguru,
		       d.presence_of_jellyfish, d.water_visibility, d.sea_background,
		       d.fish_grass, d.presence_plastic, d.beginning, d.end_time, d.notes,
		       g.id, g.id_windguru, g.name, g.site, g.latitude, g.longitude, g.zoom
		FROM dive_day d
		LEFT JOIN geographical_location g ON g.id = d.id_geographic
		WHERE d.dive_day_id = $1`, id).Scan(
		&diveDayID, &day, &month, &year, &assessment, &idWindguru,
		&jellyfish, &visibility, &seaBackground, &fishGrass, &presencePlastic,
		&beginning, &end, &notes,
		&geoID, &geoIDWindguru, &geoName, &geoSite, &geoLatitude, &geoLongitude, &geoZoom,
	)
	if err != nil {
		return model.DiveDayModel{}, mapError(err)
	}

	m := model.DiveDayModel{
		ID:                   diveDayID,
		Day:                  intOrZero(day),
		Month:                intOrZero(month),
		Year:                 intOrZero(year),
		Assessment:           intOrZero(assessment),
		IDWindguru:           idWindguru,
		Jellyfish:            intOrZero(jellyfish),
		Visibility:           intOrZero(visibility),
		SeaBackground:        intOrZero(seaBackground),
		FishGrass:            intOrZero(fishGrass),
		PresencePlastic:      intOrZero(presencePlastic),
		Beginning:            removeDashes(strOrEmpty(beginning)),
		End:                  removeDashes(strOrEmpty(end)),
		Notes:                notes,
		IDGeographicLocation: intOrZero(geoID),
	}
	if m.Notes != nil {
		n := removeDashes(*m.Notes)
		m.Notes = &n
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

	tide, err := a.findTide(day, month, year, idWindguru)
	if err != nil {
		return model.DiveDayModel{}, err
	}
	m.TideTable = tide

	fishingList, err := a.findFishingList(id)
	if err != nil {
		return model.DiveDayModel{}, err
	}
	m.FishingList = fishingList
	return m, nil
}

func (a *DiveDayAdapter) findTide(day, month, year, idWindguru *int) (*model.TideTableModel, error) {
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
	applyTideDashes(&tide)
	return &tide, nil
}

func applyTideDashes(tide *model.TideTableModel) {
	for _, p := range []**string{
		&tide.MorningHighTideTime, &tide.MorningHighTideHeight,
		&tide.AfternoonHighTideTime, &tide.AfternoonHighTideHeight,
		&tide.MorningLowTideTime, &tide.MorningLowTideHeight,
		&tide.AfternoonLowTideTime, &tide.AfternoonLowTideHeight,
	} {
		if *p != nil {
			v := removeDashes(**p)
			*p = &v
		}
	}
}

func (a *DiveDayAdapter) findFishingList(id int) ([]model.FishingModel, error) {
	rows, err := a.db.Query(ctx(), `
		SELECT f.id, f.fish_id, f.caught, fi.name, f.notes, f.weight,
		       f.latitude, f.longitude, f.latitude_img, f.longitude_img,
		       f.sighting_time, f.id_geographic, g.site
		FROM fishing f
		LEFT JOIN fish fi ON fi.id = f.fish_id
		LEFT JOIN geographical_location g ON g.id = f.id_geographic
		WHERE f.dive_day_id = $1
		ORDER BY f.id`, id)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()

	out := []model.FishingModel{}
	for rows.Next() {
		var (
			fishingID, fishID, geographicID *int
			caught                          *bool
			name, notes, site, sightingTime *string
			weight, latitude, longitude     *float64
			latitudeImg, longitudeImg       *float64
		)
		if err := rows.Scan(&fishingID, &fishID, &caught, &name, &notes, &weight,
			&latitude, &longitude, &latitudeImg, &longitudeImg,
			&sightingTime, &geographicID, &site); err != nil {
			return nil, mapError(err)
		}
		m := model.FishingModel{
			ID:                     fishingID,
			FishID:                 fishID,
			Caught:                 caught,
			Notes:                  removeDashesPtr(notes),
			Weight:                 weight,
			Latitude:               latitude,
			Longitude:              longitude,
			LatitudeImg:            latitudeImg,
			LongitudeImg:           longitudeImg,
			SightingTime:           removeDashesPtr(sightingTime),
			GeographicalLocationID: geographicID,
			IDDiveDay:              nil,
		}
		if name != nil {
			n := removeDashes(*name)
			m.Name = &n
		}
		if site != nil {
			s := removeDashes(*site)
			m.Site = &s
		}
		out = append(out, m)
	}
	return out, mapError(rows.Err())
}

func removeDashesPtr(p *string) *string {
	if p == nil {
		return nil
	}
	v := removeDashes(*p)
	return &v
}

func (a *DiveDayAdapter) Save(input model.InCreateDailyDivingModel, tideTable model.TideTableModel) (int, error) {
	var id int
	err := a.db.QueryRow(ctx(), `
		INSERT INTO dive_day (day, beginning, end_time, id_windguru, notes, year, month,
			assessment, id_geographic, presence_of_jellyfish, water_visibility,
			sea_background, fish_grass, presence_plastic)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING dive_day_id`,
		input.Day,
		removeDashes(input.Beginning),
		removeDashes(input.End),
		input.IDWindguru,
		removeDashesPtr(input.Notes),
		input.Year,
		input.Month,
		input.Assessment,
		geoID(input.GeographicalLocation),
		input.Jellyfish,
		input.Visibility,
		input.SeaBackground,
		input.FishGrass,
		input.PresencePlastic,
	).Scan(&id)
	if err != nil {
		return 0, mapError(err)
	}
	return id, nil
}

func (a *DiveDayAdapter) Update(input model.InUpdateDailyDivingModel, tideTable model.TideTableModel) (int, error) {
	if input.ID == nil {
		return 0, errs.ErrNotFound
	}
	tag, err := a.db.Exec(ctx(), `
		UPDATE dive_day SET
			day = $1, beginning = $2, end_time = $3, id_windguru = $4, notes = $5,
			year = $6, month = $7, assessment = $8,
			presence_of_jellyfish = $9, water_visibility = $10, sea_background = $11,
			fish_grass = $12, presence_plastic = $13
		WHERE dive_day_id = $14`,
		input.Day, input.Beginning, input.End, input.IDWindguru, input.Notes,
		input.Year, input.Month, input.Assessment,
		input.Jellyfish, input.Visibility, input.SeaBackground,
		input.FishGrass, input.PresencePlastic, *input.ID)
	if err != nil {
		return 0, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return 0, errs.ErrNotFound
	}
	return *input.ID, nil
}

func geoID(location *model.GeographicalLocationModel) *int {
	if location == nil {
		return nil
	}
	return location.ID
}

func (a *DiveDayAdapter) FindByFilters(zona string, page model.PageRequest) (model.Page[model.DiveDayDetailsModel], error) {
	column, err := diveDayOrderColumn(page.SortBy)
	if err != nil {
		return model.Page[model.DiveDayDetailsModel]{}, err
	}
	direction, err := normalizeOrder(page.SortDirection)
	if err != nil {
		return model.Page[model.DiveDayDetailsModel]{}, err
	}

	where, args := siteWhere(zona)

	var total int
	if err := a.db.QueryRow(ctx(),
		`SELECT COUNT(*) FROM dive_day d JOIN geographical_location g ON g.id = d.id_geographic `+where,
		args...).Scan(&total); err != nil {
		return model.Page[model.DiveDayDetailsModel]{}, mapError(err)
	}

	query := fmt.Sprintf(`
		SELECT d.dive_day_id, d.day, d.month, d.year, d.assessment, g.name
		FROM dive_day d
		JOIN geographical_location g ON g.id = d.id_geographic
		%s
		ORDER BY %s %s, d.dive_day_id ASC
		LIMIT $%d OFFSET $%d`, where, column, direction, len(args)+1, len(args)+2)

	rows, err := a.db.Query(ctx(), query, append(args, page.Size, page.Page*page.Size)...)
	if err != nil {
		return model.Page[model.DiveDayDetailsModel]{}, mapError(err)
	}
	defer rows.Close()

	content, err := scanDiveDayDetails(rows)
	if err != nil {
		return model.Page[model.DiveDayDetailsModel]{}, err
	}
	return toPage(content, total, page), nil
}

func (a *DiveDayAdapter) FindByYear(year int) ([]model.DiveDayDetailsModel, error) {
	rows, err := a.db.Query(ctx(), `
		SELECT d.dive_day_id, d.day, d.month, d.year, d.assessment, g.name
		FROM dive_day d
		JOIN geographical_location g ON g.id = d.id_geographic
		WHERE d.year = $1
		ORDER BY d.dive_day_id ASC`, year)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	return scanDiveDayDetails(rows)
}

func scanDiveDayDetails(rows pgx.Rows) ([]model.DiveDayDetailsModel, error) {
	out := []model.DiveDayDetailsModel{}
	for rows.Next() {
		var id, day, month, year, assessment *int
		var siteName *string
		if err := rows.Scan(&id, &day, &month, &year, &assessment, &siteName); err != nil {
			return nil, mapError(err)
		}
		content := model.DiveDayDetailsModel{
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

func siteWhere(zona string) (string, []any) {
	if strings.TrimSpace(zona) == "" {
		return "", nil
	}
	return "WHERE g.site = $1", []any{zona}
}

func diveDayOrderColumn(sortBy string) (string, error) {
	switch sortBy {
	case "", "id":
		return "d.dive_day_id", nil
	case "fecha", "date":
		return "d.year, d.month, d.day", nil
	case "assessment":
		return "d.assessment", nil
	default:
		return "", fmt.Errorf("%w: sortBy %q no soportado", errs.ErrInvalidData, sortBy)
	}
}

func (a *DiveDayAdapter) HasFishingRecords(id int) (bool, error) {
	var exists bool
	err := a.db.QueryRow(ctx(),
		`SELECT EXISTS (SELECT 1 FROM fishing WHERE dive_day_id = $1)`, id).Scan(&exists)
	return exists, mapError(err)
}

func (a *DiveDayAdapter) DeleteByID(id int) error {
	tag, err := a.db.Exec(ctx(), `DELETE FROM dive_day WHERE dive_day_id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}
