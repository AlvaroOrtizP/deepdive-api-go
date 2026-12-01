package usecase

import (
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// RegisterFishSighting implementa RegisterFishSightingPort y expone los dos
// métodos auxiliares que Java usa desde otros casos de uso.
type RegisterFishSighting struct {
	Sightings driven.FishSighting
	Fish      driven.Fish
}

var (
	_ driving.RegisterFishSightingPort = (*RegisterFishSighting)(nil)
	_ FishSightingService              = (*RegisterFishSighting)(nil)
)

func NewRegisterFishSighting(sightings driven.FishSighting, fish driven.Fish) *RegisterFishSighting {
	return &RegisterFishSighting{Sightings: sightings, Fish: fish}
}

func (u *RegisterFishSighting) RegisterSighting(input model.RegisterFishSightingInput) error {
	if _, err := u.Sightings.Save(model.FishSightingModel{
		FishID:       input.FishID,
		SightingDate: input.Date,
	}); err != nil {
		return err
	}
	return u.RecalculateFishSightings(input.FishID)
}

func (u *RegisterFishSighting) RecalculateFishSightings(fishID int) error {
	sightings, err := u.Sightings.FindByFishIDOrderBySightingDateAsc(fishID)
	if err != nil {
		return err
	}
	fish, err := u.Fish.GetByID(fishID)
	if err != nil {
		return err
	}
	if len(sightings) == 0 {
		return nil
	}

	dates := make([]string, 0, len(sightings))
	for _, sighting := range sightings {
		dates = append(dates, sighting.SightingDate)
	}
	sortSightingDates(dates)

	updated := fish
	updated.FirstSighting = &dates[0]
	updated.FirstLast = &dates[len(dates)-1]
	_, err = u.Fish.Update(updated)
	return err
}

func (u *RegisterFishSighting) DeleteSightingByFishIDAndDate(fishID int, sightingDate string) error {
	sighting, err := u.Sightings.FindByFishIDAndSightingDate(fishID, sightingDate)
	if err != nil {
		return err
	}
	if sighting != nil {
		if err := u.Sightings.DeleteByID(idValue(sighting.ID)); err != nil {
			return err
		}
	}
	return u.RecalculateFishSightings(fishID)
}
