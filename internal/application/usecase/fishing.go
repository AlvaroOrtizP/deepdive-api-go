package usecase

import (
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// CreateFishing implementa CreateFishingPort.
type CreateFishing struct {
	Fishing   driven.Fishing
	DiveDays  driving.SearchDiveDayByIdPort
	Sightings FishSightingService
}

var _ driving.CreateFishingPort = (*CreateFishing)(nil)

func NewCreateFishing(
	fishing driven.Fishing,
	diveDays driving.SearchDiveDayByIdPort,
	sightings FishSightingService,
) *CreateFishing {
	return &CreateFishing{Fishing: fishing, DiveDays: diveDays, Sightings: sightings}
}

func (u *CreateFishing) CreateFishing(input model.FishingModel) (int, error) {
	if invalidInteger(input.FishID) ||
		invalidString(input.Notes) ||
		invalidFloat(input.Weight) ||
		invalidFloat(input.Latitude) ||
		invalidFloat(input.Longitude) ||
		invalidInteger(input.IDDiveDay) {
		return 0, invalidFishing("Los datos para crear el Fishing no son válidos.")
	}
	if err := validateTimeOrError(stringValue(input.SightingTime)); err != nil {
		return 0, err
	}

	diveDay, err := u.DiveDays.FindByID(idValue(input.IDDiveDay))
	if err != nil {
		return 0, err
	}
	geo := diveDay.GeographicalLocation
	if geo == nil {
		return 0, internalError("GeographicalLocation is null")
	}

	id, err := u.Fishing.Save(model.FishingModel{
		ID:                     nil,
		FishID:                 input.FishID,
		Caught:                 input.Caught,
		Name:                   stringPtr(geo.Name),
		Site:                   stringPtr(geo.Site),
		Notes:                  input.Notes,
		Weight:                 input.Weight,
		Latitude:               input.Latitude,
		Longitude:              input.Longitude,
		LatitudeImg:            input.LatitudeImg,
		LongitudeImg:           input.LongitudeImg,
		IDDiveDay:              diveDay.ID,
		SightingTime:           input.SightingTime,
		GeographicalLocationID: geo.ID,
	})
	if err != nil {
		return 0, err
	}

	date := sightingDate(diveDay.Day, diveDay.Month)
	if err := u.Sightings.RegisterSighting(model.RegisterFishSightingInput{
		FishID: idValue(input.FishID),
		Date:   date,
	}); err != nil {
		return 0, err
	}
	return id, nil
}

// DeleteFishing implementa DeleteFishingPort.
type DeleteFishing struct {
	Fishing   driven.Fishing
	DiveDays  driving.SearchDiveDayByIdPort
	Sightings FishSightingService
}

var _ driving.DeleteFishingPort = (*DeleteFishing)(nil)

func NewDeleteFishing(
	fishing driven.Fishing,
	diveDays driving.SearchDiveDayByIdPort,
	sightings FishSightingService,
) *DeleteFishing {
	return &DeleteFishing{Fishing: fishing, DiveDays: diveDays, Sightings: sightings}
}

func (u *DeleteFishing) DeleteFishingByID(id int) error {
	fishing, err := u.Fishing.GetByID(id)
	if err != nil {
		return err
	}

	diveDay, err := u.DiveDays.FindByID(idValue(fishing.DiveDayID))
	if err != nil {
		return err
	}
	date := sightingDate(diveDay.Day, diveDay.Month)

	if err := u.Fishing.DeleteByID(id); err != nil {
		return err
	}
	return u.Sightings.DeleteSightingByFishIDAndDate(idValue(fishing.FishID), date)
}

// EditFishing implementa EditFishingPort.
type EditFishing struct {
	GetFishing driving.GetFishingPort
	Fish       driving.SearchFishPort
	DiveDays   driving.SearchDiveDayByIdPort
	Fishing    driven.Fishing
}

var _ driving.EditFishingPort = (*EditFishing)(nil)

func NewEditFishing(
	getFishing driving.GetFishingPort,
	fish driving.SearchFishPort,
	diveDays driving.SearchDiveDayByIdPort,
	fishing driven.Fishing,
) *EditFishing {
	return &EditFishing{GetFishing: getFishing, Fish: fish, DiveDays: diveDays, Fishing: fishing}
}

func (u *EditFishing) EditFishing(input model.InEditFishingModel) (int, error) {
	if invalidInteger(input.FishingID) || invalidInteger(input.IDDiveDay) {
		return 0, invalidFishing("Los datos para crear/editar el Fishing no son válidos.")
	}

	existing, err := u.GetFishing.GetFishingByID(idValue(input.FishingID))
	if err != nil {
		return 0, err
	}
	fish, err := u.Fish.GetFishByID(idValue(input.FishID))
	if err != nil {
		return 0, err
	}
	diveDay, err := u.DiveDays.FindByID(idValue(input.IDDiveDay))
	if err != nil {
		return 0, err
	}
	geo := diveDay.GeographicalLocation
	if geo == nil {
		return 0, internalError("GeographicalLocation is null")
	}
	if input.Caught == nil {
		return 0, internalError("Caught is null")
	}

	updated := model.FishingDetailsModel{
		Caught:                         input.Caught,
		ID:                             existing.ID,
		Notes:                          stringPtr(getOrDefault(input.Notes, stringValue(existing.Notes))),
		Weight:                         floatPtr(getOrDefault(input.Weight, floatValue(existing.Weight))),
		Latitude:                       floatPtr(getOrDefault(input.Latitude, floatValue(existing.Latitude))),
		Longitude:                      floatPtr(getOrDefault(input.Longitude, floatValue(existing.Longitude))),
		LatitudeImg:                    floatPtr(getOrDefault(input.LatitudeImg, floatValue(existing.LatitudeImg))),
		LongitudeImg:                   floatPtr(getOrDefault(input.LongitudeImg, floatValue(existing.LongitudeImg))),
		FishID:                         fish.ID,
		Name:                           stringPtr(geo.Name),
		Site:                           stringPtr(geo.Site),
		FirstSighting:                  existing.FirstSighting,
		FirstLast:                      existing.FirstLast,
		StartSeason:                    existing.StartSeason,
		EndSeason:                      existing.EndSeason,
		FirstLifeWarning:               existing.FirstLifeWarning,
		GeographieID:                   geo.ID,
		GeographieName:                 stringPtr(geo.Name),
		GeographiesSite:                stringPtr(geo.Site),
		IDWindguruGeographicalLocation: geo.IDWindguru,
		SightingTime:                   stringPtr(getOrDefault(input.SightingTime, stringValue(existing.SightingTime))),
		DiveDayID:                      diveDay.ID,
	}
	return u.Fishing.Update(updated)
}

// GetFishing implementa GetFishingPort.
type GetFishing struct {
	Fishing driven.Fishing
}

var _ driving.GetFishingPort = (*GetFishing)(nil)

func NewGetFishing(fishing driven.Fishing) *GetFishing {
	return &GetFishing{Fishing: fishing}
}

func (u *GetFishing) GetFishingByID(id int) (model.FishingDetailsModel, error) {
	return u.Fishing.GetByID(id)
}
