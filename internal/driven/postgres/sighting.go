// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/model"
)

// FishSightingAdapter implementa el puerto driven.FishSighting.
type FishSightingAdapter struct {
	db Querier
}

var _ interface {
	Save(sighting model.FishSightingModel) (model.FishSightingModel, error)
	FindByFishIDOrderBySightingDateAsc(fishID int) ([]model.FishSightingModel, error)
	FindByFishIDAndSightingDate(fishID int, sightingDate string) (*model.FishSightingModel, error)
	DeleteByID(id int) error
} = (*FishSightingAdapter)(nil)

func NewFishSighting(db Querier) *FishSightingAdapter { return &FishSightingAdapter{db: db} }

func (a *FishSightingAdapter) Save(sighting model.FishSightingModel) (model.FishSightingModel, error) {
	var id int
	err := a.db.QueryRow(ctx(),
		`INSERT INTO fish_sightings (fish_id, sighting_date) VALUES ($1, $2) RETURNING id`,
		sighting.FishID, sighting.SightingDate).Scan(&id)
	if err != nil {
		return model.FishSightingModel{}, mapError(err)
	}
	return model.FishSightingModel{ID: intPtr(id), FishID: sighting.FishID, SightingDate: sighting.SightingDate}, nil
}

func (a *FishSightingAdapter) FindByFishIDOrderBySightingDateAsc(fishID int) ([]model.FishSightingModel, error) {
	rows, err := a.db.Query(ctx(),
		`SELECT id, fish_id, sighting_date FROM fish_sightings
		 WHERE fish_id = $1 ORDER BY sighting_date ASC, id ASC`, fishID)
	if err != nil {
		return nil, mapError(err)
	}
	defer rows.Close()
	var out []model.FishSightingModel
	for rows.Next() {
		var m model.FishSightingModel
		var id int
		if err := rows.Scan(&id, &m.FishID, &m.SightingDate); err != nil {
			return nil, mapError(err)
		}
		m.ID = intPtr(id)
		out = append(out, m)
	}
	return out, mapError(rows.Err())
}

func (a *FishSightingAdapter) FindByFishIDAndSightingDate(fishID int, sightingDate string) (*model.FishSightingModel, error) {
	var m model.FishSightingModel
	var id int
	err := a.db.QueryRow(ctx(),
		`SELECT id, fish_id, sighting_date FROM fish_sightings
		 WHERE fish_id = $1 AND sighting_date = $2 ORDER BY id ASC LIMIT 1`,
		fishID, sightingDate).Scan(&id, &m.FishID, &m.SightingDate)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, mapError(err)
	}
	m.ID = intPtr(id)
	return &m, nil
}

func (a *FishSightingAdapter) DeleteByID(id int) error {
	_, err := a.db.Exec(ctx(), `DELETE FROM fish_sightings WHERE id = $1`, id)
	return mapError(err)
}
