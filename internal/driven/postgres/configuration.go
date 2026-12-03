// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"fmt"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// ConfigurationAdapter implementa el puerto driven.Configuration.
type ConfigurationAdapter struct {
	db Querier
}

var _ interface {
	GetAllConfigurationList() ([]model.ConfigurationModel, error)
	FindAll(page model.PageRequest) (model.Page[model.ConfigurationModel], error)
	GetByID(id int) (model.ConfigurationModel, error)
	Save(configuration model.ConfigurationModel) (model.ConfigurationModel, error)
	Update(id int, configuration model.ConfigurationModel) (model.ConfigurationModel, error)
	HasDiveOrFishingDayRecords(idWindguru int) (bool, error)
	DeleteByID(id int) error
} = (*ConfigurationAdapter)(nil)

func NewConfiguration(db Querier) *ConfigurationAdapter { return &ConfigurationAdapter{db: db} }

const configurationColumns = `id, active, id_windguru, id_aemet`

func scanConfiguration(row pgx.Row) (model.ConfigurationModel, error) {
	var m model.ConfigurationModel
	var id, idWindguru *int
	var active *bool
	var idAemet *string
	if err := row.Scan(&id, &active, &idWindguru, &idAemet); err != nil {
		return m, mapError(err)
	}
	m.ID = id
	m.IDWindguru = idWindguru
	m.IDAemet = idAemet
	m.Active = boolOrFalse(active)
	return m, nil
}

func boolOrFalse(b *bool) bool {
	if b == nil {
		return false
	}
	return *b
}

func (a *ConfigurationAdapter) GetAllConfigurationList() ([]model.ConfigurationModel, error) {
	rows, err := a.db.Query(ctx(), `SELECT `+configurationColumns+` FROM configuration_data ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var out []model.ConfigurationModel
	for rows.Next() {
		m, err := scanConfiguration(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, mapError(rows.Err())
}

func (a *ConfigurationAdapter) FindAll(page model.PageRequest) (model.Page[model.ConfigurationModel], error) {
	column, err := configurationOrderColumn(page.SortBy)
	if err != nil {
		return model.Page[model.ConfigurationModel]{}, err
	}
	direction, err := normalizeOrder(page.SortDirection)
	if err != nil {
		return model.Page[model.ConfigurationModel]{}, err
	}

	var total int
	if err := a.db.QueryRow(ctx(), `SELECT COUNT(*) FROM configuration_data`).Scan(&total); err != nil {
		return model.Page[model.ConfigurationModel]{}, mapError(err)
	}

	sql := fmt.Sprintf(`SELECT %s FROM configuration_data ORDER BY %s %s, id ASC LIMIT $1 OFFSET $2`,
		configurationColumns, column, direction)
	rows, err := a.db.Query(ctx(), sql, page.Size, page.Page*page.Size)
	if err != nil {
		return model.Page[model.ConfigurationModel]{}, mapError(err)
	}
	defer rows.Close()
	var out []model.ConfigurationModel
	for rows.Next() {
		m, err := scanConfiguration(rows)
		if err != nil {
			return model.Page[model.ConfigurationModel]{}, err
		}
		out = append(out, m)
	}
	if err := rows.Err(); err != nil {
		return model.Page[model.ConfigurationModel]{}, mapError(err)
	}
	if out == nil {
		out = []model.ConfigurationModel{}
	}
	return toPage(out, total, page), nil
}

func configurationOrderColumn(sortBy string) (string, error) {
	switch sortBy {
	case "", "id":
		return "id", nil
	case "active":
		return "active", nil
	case "idAemet":
		return "id_aemet", nil
	case "idWindguru":
		return "id_windguru", nil
	default:
		return "", fmt.Errorf("%w: sortBy %q no soportado", errs.ErrInvalidData, sortBy)
	}
}

func (a *ConfigurationAdapter) GetByID(id int) (model.ConfigurationModel, error) {
	m, err := scanConfiguration(a.db.QueryRow(ctx(),
		`SELECT `+configurationColumns+` FROM configuration_data WHERE id = $1`, id))
	if err != nil {
		return model.ConfigurationModel{}, err
	}
	return m, nil
}

func (a *ConfigurationAdapter) Save(configuration model.ConfigurationModel) (model.ConfigurationModel, error) {
	args := []any{configuration.Active, configuration.IDWindguru, configuration.IDAemet}
	sql := `INSERT INTO configuration_data (active, id_windguru, id_aemet) VALUES ($1, $2, $3) RETURNING id`
	if configuration.ID != nil {
		args = append(args, *configuration.ID)
		sql = `INSERT INTO configuration_data (id, active, id_windguru, id_aemet)
		       VALUES ($4, $1, $2, $3)
		       ON CONFLICT (id) DO UPDATE
		       SET active = EXCLUDED.active, id_windguru = EXCLUDED.id_windguru, id_aemet = EXCLUDED.id_aemet
		       RETURNING id`
	}
	var id int
	if err := a.db.QueryRow(ctx(), sql, args...).Scan(&id); err != nil {
		return model.ConfigurationModel{}, mapError(err)
	}
	return a.GetByID(id)
}

func (a *ConfigurationAdapter) Update(id int, configuration model.ConfigurationModel) (model.ConfigurationModel, error) {
	tag, err := a.db.Exec(ctx(),
		`UPDATE configuration_data SET active = $1, id_windguru = $2, id_aemet = $3 WHERE id = $4`,
		configuration.Active, configuration.IDWindguru, configuration.IDAemet, id)
	if err != nil {
		return model.ConfigurationModel{}, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return model.ConfigurationModel{}, errs.ErrNotFound
	}
	return a.GetByID(id)
}

func (a *ConfigurationAdapter) HasDiveOrFishingDayRecords(idWindguru int) (bool, error) {
	if idWindguru == 0 {
		return false, nil
	}
	var exists bool
	err := a.db.QueryRow(ctx(), `
		SELECT EXISTS (
			SELECT 1 FROM dive_day WHERE id_windguru = $1
			UNION ALL
			SELECT 1 FROM fishing_day WHERE id_windguru_wind = $1 OR id_windguru_tide = $1
		)`, idWindguru).Scan(&exists)
	return exists, mapError(err)
}

func (a *ConfigurationAdapter) DeleteByID(id int) error {
	tag, err := a.db.Exec(ctx(), `DELETE FROM configuration_data WHERE id = $1`, id)
	if err != nil {
		return mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return errs.ErrNotFound
	}
	return nil
}
