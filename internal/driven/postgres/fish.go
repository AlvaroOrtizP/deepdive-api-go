// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// FishAdapter implementa el puerto driven.Fish.
type FishAdapter struct {
	db Querier
}

var _ interface {
	GetAllFishList() ([]model.FishModel, error)
	GetByID(id int) (model.FishModel, error)
	Update(fish model.FishModel) (model.FishModel, error)
	Save(fish model.FishModel) (model.FishModel, error)
	GetFishDetailsByID(id int) (model.FishDetailsModel, error)
	ExistsByNameAndSite(name string, site string) (bool, error)
} = (*FishAdapter)(nil)

func NewFish(db Querier) *FishAdapter { return &FishAdapter{db: db} }

const fishColumns = `id, name, site, first_sighting, first_last, start_season, end_season, first_life_warning`

func scanFish(row pgx.Row) (model.FishModel, error) {
	var m model.FishModel
	var id *int
	var name, site *string
	var firstSighting, firstLast, startSeason, endSeason, firstLifeWarning *string
	if err := row.Scan(&id, &name, &site, &firstSighting, &firstLast, &startSeason, &endSeason, &firstLifeWarning); err != nil {
		return m, mapError(err)
	}
	m.ID = id
	m.Name = strOrEmpty(name)
	m.Site = strOrEmpty(site)
	m.FirstSighting = firstSighting
	m.FirstLast = firstLast
	m.StartSeason = startSeason
	m.EndSeason = endSeason
	m.FirstLifeWarning = firstLifeWarning
	return m, nil
}

func (a *FishAdapter) GetAllFishList() ([]model.FishModel, error) {
	rows, err := a.db.Query(ctx(), `SELECT `+fishColumns+` FROM fish ORDER BY id`)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var out []model.FishModel
	for rows.Next() {
		m, err := scanFish(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, mapError(rows.Err())
}

func (a *FishAdapter) GetByID(id int) (model.FishModel, error) {
	m, err := scanFish(a.db.QueryRow(ctx(),
		`SELECT `+fishColumns+` FROM fish WHERE id = $1`, id))
	if err != nil {
		return model.FishModel{}, err
	}
	return m, nil
}

func (a *FishAdapter) Update(fish model.FishModel) (model.FishModel, error) {
	if fish.ID == nil {
		return model.FishModel{}, errs.ErrNotFound
	}
	tag, err := a.db.Exec(ctx(),
		`UPDATE fish
		 SET name = $1, site = $2, first_sighting = $3, first_last = $4,
		     start_season = $5, end_season = $6, first_life_warning = $7
		 WHERE id = $8`,
		fish.Name, fish.Site, fish.FirstSighting, fish.FirstLast,
		fish.StartSeason, fish.EndSeason, fish.FirstLifeWarning, *fish.ID)
	if err != nil {
		return model.FishModel{}, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return model.FishModel{}, errs.ErrNotFound
	}
	return a.GetByID(*fish.ID)
}

func (a *FishAdapter) Save(fish model.FishModel) (model.FishModel, error) {
	var id int
	if fish.ID == nil {
		err := a.db.QueryRow(ctx(),
			`INSERT INTO fish (name, site, first_sighting, first_last, start_season, end_season, first_life_warning)
			 VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`,
			fish.Name, fish.Site, fish.FirstSighting, fish.FirstLast,
			fish.StartSeason, fish.EndSeason, fish.FirstLifeWarning,
		).Scan(&id)
		if err != nil {
			return model.FishModel{}, mapError(err)
		}
	} else {
		err := a.db.QueryRow(ctx(),
			`INSERT INTO fish (id, name, site, first_sighting, first_last, start_season, end_season, first_life_warning)
			 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
			 ON CONFLICT (id) DO UPDATE SET
			   name = EXCLUDED.name, site = EXCLUDED.site,
			   first_sighting = EXCLUDED.first_sighting, first_last = EXCLUDED.first_last,
			   start_season = EXCLUDED.start_season, end_season = EXCLUDED.end_season,
			   first_life_warning = EXCLUDED.first_life_warning
			 RETURNING id`,
			*fish.ID, fish.Name, fish.Site, fish.FirstSighting, fish.FirstLast,
			fish.StartSeason, fish.EndSeason, fish.FirstLifeWarning,
		).Scan(&id)
		if err != nil {
			return model.FishModel{}, mapError(err)
		}
	}
	return a.GetByID(id)
}

func (a *FishAdapter) GetFishDetailsByID(id int) (model.FishDetailsModel, error) {
	fish, err := a.GetByID(id)
	if err != nil {
		return model.FishDetailsModel{}, err
	}

	rows, err := a.db.Query(ctx(),
		`SELECT latitude, longitude FROM fishing WHERE fish_id = $1 ORDER BY id`, id)
	if err != nil {
		return model.FishDetailsModel{}, mapError(err)
	}
	defer rows.Close()

	fishingList := []model.FishingLocationModel{}
	for rows.Next() {
		var latitude, longitude *float64
		if err := rows.Scan(&latitude, &longitude); err != nil {
			return model.FishDetailsModel{}, mapError(err)
		}
		fishingList = append(fishingList, model.FishingLocationModel{Latitude: latitude, Longitude: longitude})
	}
	if err := rows.Err(); err != nil {
		return model.FishDetailsModel{}, mapError(err)
	}

	return model.FishDetailsModel{
		ID:            fish.ID,
		Name:          strPtr(fish.Name),
		FirstSighting: fish.FirstSighting,
		FirstLast:     fish.FirstLast,
		FishingList:   fishingList,
	}, nil
}

func (a *FishAdapter) ExistsByNameAndSite(name string, site string) (bool, error) {
	var exists bool
	err := a.db.QueryRow(ctx(),
		`SELECT EXISTS (SELECT 1 FROM fish WHERE name = $1 AND site = $2)`, name, site).Scan(&exists)
	return exists, mapError(err)
}
