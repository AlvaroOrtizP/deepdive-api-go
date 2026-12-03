// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"errors"

	"github.com/jackc/pgx/v5"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// FishingDayCatchAdapter implementa el puerto driven.FishingDayCatch.
type FishingDayCatchAdapter struct {
	db Querier
}

var _ interface {
	Save(input model.FishingDayCatchModel) (int, error)
	FindByID(id int) (model.FishingDayCatchModel, error)
	Update(input model.FishingDayCatchModel) (int, error)
	DeleteByID(id int) error
} = (*FishingDayCatchAdapter)(nil)

func NewFishingDayCatch(db Querier) *FishingDayCatchAdapter {
	return &FishingDayCatchAdapter{db: db}
}

func (a *FishingDayCatchAdapter) Save(input model.FishingDayCatchModel) (int, error) {
	var id int
	err := a.db.QueryRow(ctx(), `
		INSERT INTO fishing_day_catch (fish_id, fishing_day_id, id_geographic,
			latitude, longitude, weight, sighting_time, caught, notes,
			latitude_img, longitude_img, id_bait)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		RETURNING fishing_day_catch_id`,
		input.FishID, input.IDFishingDay, input.GeographicalLocationID,
		input.Latitude, input.Longitude, input.Weight, input.SightingTime, boolOrFalse(input.Caught), input.Notes,
		input.LatitudeImg, input.LongitudeImg, input.IDBait,
	).Scan(&id)
	if err != nil {
		return 0, mapError(err)
	}
	return id, nil
}

func (a *FishingDayCatchAdapter) FindByID(id int) (model.FishingDayCatchModel, error) {
	var m model.FishingDayCatchModel
	var (
		catchID, fishID, baitID, geographicID *int
		caught                                *bool
		notes, name, site, baitName           *string
		sightingTime                          *string
		weight, latitude, longitude           *float64
		latitudeImg, longitudeImg             *float64
	)
	err := a.db.QueryRow(ctx(), `
		SELECT c.fishing_day_catch_id, c.notes, c.caught, c.weight,
		       c.latitude, c.longitude, c.latitude_img, c.longitude_img, c.sighting_time,
		       f.id, f.name, b.id, b.name, g.site, g.id
		FROM fishing_day_catch c
		LEFT JOIN fish f ON f.id = c.fish_id
		LEFT JOIN bait b ON b.id = c.id_bait
		LEFT JOIN geographical_location g ON g.id = c.id_geographic
		WHERE c.fishing_day_catch_id = $1`, id).Scan(
		&catchID, &notes, &caught, &weight,
		&latitude, &longitude, &latitudeImg, &longitudeImg, &sightingTime,
		&fishID, &name, &baitID, &baitName, &site, &geographicID,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return model.FishingDayCatchModel{}, nil
		}
		return model.FishingDayCatchModel{}, mapError(err)
	}

	m.ID = catchID
	m.Notes = notes
	m.Caught = caught
	m.Weight = weight
	m.Latitude = latitude
	m.Longitude = longitude
	m.LatitudeImg = latitudeImg
	m.LongitudeImg = longitudeImg
	m.SightingTime = sightingTime
	m.FishID = fishID
	m.Name = name
	m.IDBait = baitID
	m.BaitName = baitName
	m.Site = site
	m.GeographicalLocationID = geographicID
	// Java deja idFishingDay a null en este mapper.
	m.IDFishingDay = nil
	return m, nil
}

func (a *FishingDayCatchAdapter) Update(input model.FishingDayCatchModel) (int, error) {
	if input.ID == nil {
		return 0, errs.ErrNotFound
	}
	tag, err := a.db.Exec(ctx(), `
		UPDATE fishing_day_catch SET
			fish_id = $1, fishing_day_id = $2, id_geographic = $3,
			latitude = $4, longitude = $5, weight = $6, sighting_time = $7,
			caught = $8, notes = $9, latitude_img = $10, longitude_img = $11,
			id_bait = $12
		WHERE fishing_day_catch_id = $13`,
		input.FishID, input.IDFishingDay, input.GeographicalLocationID,
		input.Latitude, input.Longitude, input.Weight, input.SightingTime,
		boolOrFalse(input.Caught), input.Notes, input.LatitudeImg, input.LongitudeImg,
		input.IDBait, *input.ID)
	if err != nil {
		return 0, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return 0, errs.ErrNotFound
	}
	return *input.ID, nil
}

func (a *FishingDayCatchAdapter) DeleteByID(id int) error {
	_, err := a.db.Exec(ctx(), `DELETE FROM fishing_day_catch WHERE fishing_day_catch_id = $1`, id)
	return mapError(err)
}
