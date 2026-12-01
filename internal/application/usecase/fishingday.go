package usecase

import (
	"fmt"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// CreateFishingDay implementa CreateFishingDayPort.
type CreateFishingDay struct {
	Locations   driving.SearchGeographicalByIdPort
	FishingDays driven.FishingDay
	TideTables  driven.TideTable
}

var _ driving.CreateFishingDayPort = (*CreateFishingDay)(nil)

func NewCreateFishingDay(
	locations driving.SearchGeographicalByIdPort,
	fishingDays driven.FishingDay,
	tideTables driven.TideTable,
) *CreateFishingDay {
	return &CreateFishingDay{Locations: locations, FishingDays: fishingDays, TideTables: tideTables}
}

func (u *CreateFishingDay) CreateFishingDay(input model.InCreateFishingDayModel) (int, error) {
	if err := validateTimeOrError(input.Beginning); err != nil {
		return 0, err
	}
	if err := validateTimeOrError(input.End); err != nil {
		return 0, err
	}

	location, tideTable, err := findLocationAndTide(
		u.Locations, u.TideTables, input.IDGeographicLocation, input.Day, input.Month, input.Year,
	)
	if err != nil {
		return 0, err
	}

	toCreate := input
	toCreate.ID = nil
	toCreate.GeographicalLocation = location
	return u.FishingDays.Save(toCreate, tideTable)
}

// CreateFishingDayCatch implementa CreateFishingDayCatchPort.
type CreateFishingDayCatch struct {
	FishingDays driven.FishingDay
	Catches     driven.FishingDayCatch
	Baits       driven.Bait
	Sightings   FishSightingService
}

var _ driving.CreateFishingDayCatchPort = (*CreateFishingDayCatch)(nil)

func NewCreateFishingDayCatch(
	fishingDays driven.FishingDay,
	catches driven.FishingDayCatch,
	baits driven.Bait,
	sightings FishSightingService,
) *CreateFishingDayCatch {
	return &CreateFishingDayCatch{
		FishingDays: fishingDays,
		Catches:     catches,
		Baits:       baits,
		Sightings:   sightings,
	}
}

func (u *CreateFishingDayCatch) CreateFishingDayCatch(input model.InCreateFishingDayCatchModel) (int, error) {
	if invalidInteger(input.FishID) ||
		invalidString(input.Notes) ||
		invalidFloat(input.Weight) ||
		invalidFloat(input.Latitude) ||
		invalidFloat(input.Longitude) ||
		invalidFloat(input.LatitudeImg) ||
		invalidFloat(input.LongitudeImg) ||
		invalidInteger(input.IDFishingDay) ||
		invalidInteger(input.IDBait) {
		return 0, invalidFishing("Los datos para crear la captura del día de pesca no son válidos.")
	}
	if err := validateTimeOrError(stringValue(input.SightingTime)); err != nil {
		return 0, err
	}

	exists, err := u.Baits.ExistsByID(idValue(input.IDBait))
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, notFound(fmt.Sprintf("Cebo no encontrado con id: %d", idValue(input.IDBait)))
	}

	fishingDay, err := u.FishingDays.FindByID(idValue(input.IDFishingDay))
	if err != nil {
		return 0, err
	}
	geo := fishingDay.GeographicalLocation
	if geo == nil {
		return 0, internalError("GeographicalLocation is null")
	}

	toSave := input
	toSave.ID = nil
	toSave.Name = stringPtr(geo.Name)
	toSave.Site = stringPtr(geo.Site)
	toSave.IDFishingDay = fishingDay.ID
	toSave.BaitName = nil
	toSave.GeographicalLocationID = geo.ID

	if _, err := u.Catches.Save(toSave); err != nil {
		return 0, err
	}

	date := sightingDate(fishingDay.Day, fishingDay.Month)
	if err := u.Sightings.RegisterSighting(model.RegisterFishSightingInput{
		FishID: idValue(input.FishID),
		Date:   date,
	}); err != nil {
		return 0, err
	}

	// Java devuelve el id del día de pesca, no el de la captura creada.
	return idValue(fishingDay.ID), nil
}

// DeleteFishingDayCatch implementa DeleteFishingDayCatchPort.
type DeleteFishingDayCatch struct {
	Catches     driven.FishingDayCatch
	FishingDays driven.FishingDay
	Sightings   FishSightingService
}

var _ driving.DeleteFishingDayCatchPort = (*DeleteFishingDayCatch)(nil)

func NewDeleteFishingDayCatch(
	catches driven.FishingDayCatch,
	fishingDays driven.FishingDay,
	sightings FishSightingService,
) *DeleteFishingDayCatch {
	return &DeleteFishingDayCatch{Catches: catches, FishingDays: fishingDays, Sightings: sightings}
}

func (u *DeleteFishingDayCatch) DeleteFishingDayCatchByID(id int) error {
	existing, err := u.Catches.FindByID(id)
	if err != nil {
		return err
	}
	if existing.ID == nil {
		return notFound(fmt.Sprintf("Captura no encontrada con id: %d", id))
	}

	fishingDay, err := u.FishingDays.FindByID(idValue(existing.IDFishingDay))
	if err != nil {
		return err
	}
	date := sightingDate(fishingDay.Day, fishingDay.Month)

	if err := u.Catches.DeleteByID(id); err != nil {
		return err
	}
	if existing.FishID == nil {
		return nil
	}
	return u.Sightings.DeleteSightingByFishIDAndDate(*existing.FishID, date)
}

// DeleteFishingDay implementa DeleteFishingDayPort.
type DeleteFishingDay struct {
	FishingDays driven.FishingDay
}

var _ driving.DeleteFishingDayPort = (*DeleteFishingDay)(nil)

func NewDeleteFishingDay(fishingDays driven.FishingDay) *DeleteFishingDay {
	return &DeleteFishingDay{FishingDays: fishingDays}
}

func (u *DeleteFishingDay) DeleteFishingDay(id int) error {
	if _, err := u.FishingDays.FindByID(id); err != nil {
		return err
	}

	inUse, err := u.FishingDays.HasCatches(id)
	if err != nil {
		return err
	}
	if inUse {
		return errs.NewInUse(errs.ResourceFishingDay, id)
	}
	return u.FishingDays.DeleteByID(id)
}

// EditFishingDayCatch implementa EditFishingDayCatchPort.
type EditFishingDayCatch struct {
	Catches driven.FishingDayCatch
	Baits   driven.Bait
}

var _ driving.EditFishingDayCatchPort = (*EditFishingDayCatch)(nil)

func NewEditFishingDayCatch(catches driven.FishingDayCatch, baits driven.Bait) *EditFishingDayCatch {
	return &EditFishingDayCatch{Catches: catches, Baits: baits}
}

func (u *EditFishingDayCatch) EditFishingDayCatch(input model.InEditFishingDayCatchModel) (int, error) {
	if invalidInteger(input.IDFishingDayCatch) ||
		invalidInteger(input.FishID) ||
		invalidString(input.Notes) ||
		invalidFloat(input.Weight) ||
		invalidFloat(input.Latitude) ||
		invalidFloat(input.Longitude) ||
		invalidFloat(input.LatitudeImg) ||
		invalidFloat(input.LongitudeImg) ||
		invalidInteger(input.IDBait) {
		return 0, invalidFishing("Los datos para editar la captura del dia de pesca no son validos.")
	}
	if err := validateTimeOrError(stringValue(input.SightingTime)); err != nil {
		return 0, err
	}

	exists, err := u.Baits.ExistsByID(idValue(input.IDBait))
	if err != nil {
		return 0, err
	}
	if !exists {
		return 0, notFound(fmt.Sprintf("Cebo no encontrado con id: %d", idValue(input.IDBait)))
	}

	existing, err := u.Catches.FindByID(idValue(input.IDFishingDayCatch))
	if err != nil {
		return 0, err
	}
	if existing.ID == nil {
		return 0, notFound(fmt.Sprintf("Captura no encontrada con id: %d", idValue(input.IDFishingDayCatch)))
	}

	updated := model.FishingDayCatchModel{
		ID:                     existing.ID,
		FishID:                 input.FishID,
		Caught:                 input.Caught,
		Name:                   existing.Name,
		Site:                   existing.Site,
		Notes:                  input.Notes,
		Weight:                 input.Weight,
		Latitude:               input.Latitude,
		Longitude:              input.Longitude,
		LatitudeImg:            input.LatitudeImg,
		LongitudeImg:           input.LongitudeImg,
		IDFishingDay:           existing.IDFishingDay,
		SightingTime:           input.SightingTime,
		IDBait:                 input.IDBait,
		BaitName:               existing.BaitName,
		GeographicalLocationID: existing.GeographicalLocationID,
	}
	return u.Catches.Update(updated)
}

// GetFishingDayCatch implementa GetFishingDayCatchPort.
type GetFishingDayCatch struct {
	Catches driven.FishingDayCatch
}

var _ driving.GetFishingDayCatchPort = (*GetFishingDayCatch)(nil)

func NewGetFishingDayCatch(catches driven.FishingDayCatch) *GetFishingDayCatch {
	return &GetFishingDayCatch{Catches: catches}
}

func (u *GetFishingDayCatch) FindByID(id int) (model.FishingDayCatchModel, error) {
	catchModel, err := u.Catches.FindByID(id)
	if err != nil {
		return model.FishingDayCatchModel{}, err
	}
	if catchModel.ID == nil {
		return model.FishingDayCatchModel{}, notFound(fmt.Sprintf("Captura no encontrada con id: %d", id))
	}
	return catchModel, nil
}

// GetFishingDayByID implementa GetFishingDayPort.
type GetFishingDayByID struct {
	FishingDays    driven.FishingDay
	WindConditions driving.GetDeepDiveByDaysPort
}

var _ driving.GetFishingDayPort = (*GetFishingDayByID)(nil)

func NewGetFishingDayByID(fishingDays driven.FishingDay, windConditions driving.GetDeepDiveByDaysPort) *GetFishingDayByID {
	return &GetFishingDayByID{FishingDays: fishingDays, WindConditions: windConditions}
}

func (u *GetFishingDayByID) FindByID(id int) (model.FishingDayModel, error) {
	base, err := u.FishingDays.FindByID(id)
	if err != nil {
		return model.FishingDayModel{}, err
	}
	if base.GeographicalLocation == nil {
		return model.FishingDayModel{}, internalError("GeographicalLocation is null")
	}

	page, err := u.WindConditions.GetDeepDiveDataByDays(model.GetDataWeekRequestModel{
		Page:       intPtr(0),
		Size:       intPtr(14),
		IDWindguru: base.GeographicalLocation.IDWindguru,
		FromYear:   intPtr(base.Year),
		FromMonth:  intPtr(base.Month),
		FromDay:    intPtr(base.Day),
		ToYear:     intPtr(base.Year),
		ToMonth:    intPtr(base.Month),
		ToDay:      intPtr(base.Day),
	})
	if err != nil {
		return model.FishingDayModel{}, err
	}

	base.WindConditions = page.Content
	return base, nil
}

// SearchFishingDaysByFilters implementa SearchFishingDaysByFiltersPort.
type SearchFishingDaysByFilters struct {
	FishingDays driven.FishingDay
}

var _ driving.SearchFishingDaysByFiltersPort = (*SearchFishingDaysByFilters)(nil)

func NewSearchFishingDaysByFilters(fishingDays driven.FishingDay) *SearchFishingDaysByFilters {
	return &SearchFishingDaysByFilters{FishingDays: fishingDays}
}

func (u *SearchFishingDaysByFilters) FindByFilters(zona string, page model.PageRequest) (model.Page[model.FishingDayDetailsModel], error) {
	result, err := u.FishingDays.FindByFilters(zona, page)
	if err != nil {
		return model.Page[model.FishingDayDetailsModel]{}, err
	}
	if result.Content == nil {
		return emptyPage[model.FishingDayDetailsModel](page), nil
	}
	return result, nil
}

// SearchFishingDaysByYear implementa SearchFishingDaysByYearPort.
type SearchFishingDaysByYear struct {
	FishingDays driven.FishingDay
}

var _ driving.SearchFishingDaysByYearPort = (*SearchFishingDaysByYear)(nil)

func NewSearchFishingDaysByYear(fishingDays driven.FishingDay) *SearchFishingDaysByYear {
	return &SearchFishingDaysByYear{FishingDays: fishingDays}
}

func (u *SearchFishingDaysByYear) FindByYear(year int) ([]model.FishingDayDetailsModel, error) {
	result, err := u.FishingDays.FindByYear(year)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return []model.FishingDayDetailsModel{}, nil
	}
	return result, nil
}
