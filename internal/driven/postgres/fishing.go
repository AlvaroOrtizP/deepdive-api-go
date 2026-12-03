// Package postgres contiene los adaptadores driven sobre PostgreSQL.
package postgres

import (
	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

// FishingAdapter implementa el puerto driven.Fishing.
type FishingAdapter struct {
	db Querier
}

var _ interface {
	Save(input model.FishingModel) (int, error)
	GetByID(id int) (model.FishingDetailsModel, error)
	Update(existing model.FishingDetailsModel) (int, error)
	DeleteByID(id int) error
} = (*FishingAdapter)(nil)

func NewFishing(db Querier) *FishingAdapter { return &FishingAdapter{db: db} }

func (a *FishingAdapter) Save(input model.FishingModel) (int, error) {
	var id int
	err := a.db.QueryRow(ctx(),
		`INSERT INTO fishing (fish_id, notes, caught, weight, latitude, longitude,
			id_geographic, dive_day_id, sighting_time, latitude_img, longitude_img)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11) RETURNING id`,
		input.FishID, input.Notes, input.Caught, input.Weight, input.Latitude, input.Longitude,
		input.GeographicalLocationID, input.IDDiveDay, input.SightingTime, input.LatitudeImg, input.LongitudeImg,
	).Scan(&id)
	if err != nil {
		return 0, mapError(err)
	}
	return id, nil
}

func (a *FishingAdapter) GetByID(id int) (model.FishingDetailsModel, error) {
	var m model.FishingDetailsModel
	var (
		idPtr, fishID, geographicID, idWindguru, diveDayID          *int
		caught                                                      *bool
		notes, name, site                                           *string
		firstSighting, firstLast, startSeason, endSeason, firstLife *string
		geographicName, geographiesSite, sightingTime               *string
		weight, latitude, longitude, latitudeImg, longitudeImg      *float64
	)
	err := a.db.QueryRow(ctx(), `
		SELECT fishing.id, fishing.notes, fishing.caught, fishing.weight,
		       fishing.latitude, fishing.longitude, fishing.latitude_img, fishing.longitude_img,
		       fishing.sighting_time,
		       fish.id, fish.name, fish.site, fish.first_sighting, fish.first_last,
		       fish.start_season, fish.end_season, fish.first_sighting,
		       g.id, g.name, g.site, g.id_windguru,
		       d.dive_day_id
		FROM fishing
		LEFT JOIN fish ON fish.id = fishing.fish_id
		LEFT JOIN geographical_location g ON g.id = fishing.id_geographic
		LEFT JOIN dive_day d ON d.dive_day_id = fishing.dive_day_id
		WHERE fishing.id = $1`, id).Scan(
		&idPtr, &notes, &caught, &weight,
		&latitude, &longitude, &latitudeImg, &longitudeImg,
		&sightingTime,
		&fishID, &name, &site, &firstSighting, &firstLast,
		&startSeason, &endSeason, &firstLife,
		&geographicID, &geographicName, &geographiesSite, &idWindguru,
		&diveDayID,
	)
	if err != nil {
		return model.FishingDetailsModel{}, mapError(err)
	}

	m.ID = idPtr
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
	m.Site = site
	m.FirstSighting = firstSighting
	m.FirstLast = firstLast
	m.StartSeason = startSeason
	m.EndSeason = endSeason
	m.FirstLifeWarning = firstLife
	m.GeographieID = geographicID
	m.GeographieName = geographicName
	m.GeographiesSite = geographiesSite
	m.IDWindguruGeographicalLocation = idWindguru
	m.DiveDayID = diveDayID
	return m, nil
}

func (a *FishingAdapter) Update(existing model.FishingDetailsModel) (int, error) {
	if existing.ID == nil {
		return 0, errs.ErrNotFound
	}
	tag, err := a.db.Exec(ctx(), `
		UPDATE fishing SET
			fish_id = $1, notes = $2, caught = $3, weight = $4,
			latitude = $5, longitude = $6, latitude_img = $7, longitude_img = $8,
			sighting_time = $9, id_geographic = $10, dive_day_id = $11
		WHERE id = $12`,
		existing.FishID, existing.Notes, existing.Caught, existing.Weight,
		existing.Latitude, existing.Longitude, existing.LatitudeImg, existing.LongitudeImg,
		existing.SightingTime, existing.GeographieID, existing.DiveDayID, *existing.ID)
	if err != nil {
		return 0, mapError(err)
	}
	if tag.RowsAffected() == 0 {
		return 0, errs.ErrNotFound
	}
	return *existing.ID, nil
}

func (a *FishingAdapter) DeleteByID(id int) error {
	_, err := a.db.Exec(ctx(), `DELETE FROM fishing WHERE id = $1`, id)
	return mapError(err)
}
