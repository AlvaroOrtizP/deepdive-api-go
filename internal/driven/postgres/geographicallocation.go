// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// GeographicalLocationAdapter implementa el puerto driven.GeographicalLocation.
type GeographicalLocationAdapter struct {
	db Querier
}

var _ interface {
	FindByID(idGeograficLocation int) (model.GeographicalLocationModel, error)
	FindByNameAndSite(name string, site string) (*model.GeographicalLocationModel, error)
	FindAll() ([]model.GeographicalLocationModel, error)
	Save(location model.GeographicalLocationModel) (model.GeographicalLocationModel, error)
	DeleteByID(id int) error
} = (*GeographicalLocationAdapter)(nil)

func NewGeographicalLocation(db Querier) *GeographicalLocationAdapter {
	return &GeographicalLocationAdapter{db: db}
}

const geographicalLocationColumns = `id, name, site, id_windguru, latitude, longitude, zoom`

func scanGeographicalLocation(row pgx.Row) (model.GeographicalLocationModel, error) {
	var m model.GeographicalLocationModel
	var id, idWindguru *int
	var latitude, longitude, zoom *float64
	if err := row.Scan(&id, &m.Name, &m.Site, &idWindguru, &latitude, &longitude, &zoom); err != nil {
		return m, mapError(err)
	}
	m.ID = id
	m.IDWindguru = idWindguru
	m.Latitude = latitude
	m.Longitude = longitude
	m.Zoom = zoom
	return m, nil
}

func (a *GeographicalLocationAdapter) FindByID(idGeograficLocation int) (model.GeographicalLocationModel, error) {
	m, err := scanGeographicalLocation(a.db.QueryRow(ctx(),
		`SELECT `+geographicalLocationColumns+` FROM geographical_location WHERE id = $1`, idGeograficLocation))
	if err != nil {
		return model.GeographicalLocationModel{}, err
	}
	return m, nil
}

func (a *GeographicalLocationAdapter) FindByNameAndSite(name string, site string) (*model.GeographicalLocationModel, error) {
	m, err := scanGeographicalLocation(a.db.QueryRow(ctx(),
		`SELECT `+geographicalLocationColumns+` FROM geographical_location WHERE name = $1 AND site = $2`, name, site))
	if err != nil {
		if errors.Is(err, errs.ErrNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (a *GeographicalLocationAdapter) FindAll() ([]model.GeographicalLocationModel, error) {
	rows, err := a.db.Query(ctx(), `SELECT `+geographicalLocationColumns+` FROM geographical_location ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var out []model.GeographicalLocationModel
	for rows.Next() {
		m, err := scanGeographicalLocation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, mapError(rows.Err())
}

func (a *GeographicalLocationAdapter) Save(location model.GeographicalLocationModel) (model.GeographicalLocationModel, error) {
	var id int
	if location.ID == nil {
		err := a.db.QueryRow(ctx(),
			`INSERT INTO geographical_location (name, site, id_windguru, latitude, longitude, zoom)
			 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
			location.Name, location.Site, location.IDWindguru, location.Latitude, location.Longitude, location.Zoom,
		).Scan(&id)
		if err != nil {
			return model.GeographicalLocationModel{}, mapError(err)
		}
	} else {
		tag, err := a.db.Exec(ctx(),
			`UPDATE geographical_location
			 SET name = $1, site = $2, id_windguru = $3, latitude = $4, longitude = $5, zoom = $6
			 WHERE id = $7`,
			location.Name, location.Site, location.IDWindguru, location.Latitude, location.Longitude, location.Zoom, *location.ID)
		if err != nil {
			return model.GeographicalLocationModel{}, mapError(err)
		}
		if tag.RowsAffected() == 0 {
			return model.GeographicalLocationModel{}, errs.ErrNotFound
		}
		id = *location.ID
	}
	return a.FindByID(id)
}

func (a *GeographicalLocationAdapter) DeleteByID(id int) error {
	tag, err := a.db.Exec(ctx(), `DELETE FROM geographical_location WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}
