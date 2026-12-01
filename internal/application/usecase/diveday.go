// Package usecase contiene los casos de uso del dominio portados desde Java.
package usecase

import (
	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// CreateDiveDay implementa CreateDiveDayPort.
type CreateDiveDay struct {
	Locations  driving.SearchGeographicalByIdPort
	DiveDays   driven.DiveDay
	TideTables driven.TideTable
}

var _ driving.CreateDiveDayPort = (*CreateDiveDay)(nil)

func NewCreateDiveDay(
	locations driving.SearchGeographicalByIdPort,
	diveDays driven.DiveDay,
	tideTables driven.TideTable,
) *CreateDiveDay {
	return &CreateDiveDay{Locations: locations, DiveDays: diveDays, TideTables: tideTables}
}

func (u *CreateDiveDay) CreateDiveDay(input model.InCreateDailyDivingModel) (int, error) {
	location, tideTable, err := findLocationAndTide(
		u.Locations, u.TideTables, input.IDGeographicLocation, input.Day, input.Month, input.Year,
	)
	if err != nil {
		return 0, err
	}

	toCreate := input
	toCreate.ID = nil
	toCreate.IDWindguru = location.IDWindguru
	toCreate.GeographicalLocation = location
	return u.DiveDays.Save(toCreate, tideTable)
}

// UpdateDiveDay implementa UpdateDiveDayPort.
type UpdateDiveDay struct {
	Locations  driving.SearchGeographicalByIdPort
	DiveDays   driven.DiveDay
	TideTables driven.TideTable
}

var _ driving.UpdateDiveDayPort = (*UpdateDiveDay)(nil)

func NewUpdateDiveDay(
	locations driving.SearchGeographicalByIdPort,
	diveDays driven.DiveDay,
	tideTables driven.TideTable,
) *UpdateDiveDay {
	return &UpdateDiveDay{Locations: locations, DiveDays: diveDays, TideTables: tideTables}
}

func (u *UpdateDiveDay) UpdateDiveDay(input model.InUpdateDailyDivingModel) (int, error) {
	location, tideTable, err := findLocationAndTide(
		u.Locations, u.TideTables, input.IDGeographicLocation, input.Day, input.Month, input.Year,
	)
	if err != nil {
		return 0, err
	}

	toUpdate := input
	toUpdate.IDWindguru = location.IDWindguru
	toUpdate.GeographicalLocation = location
	return u.DiveDays.Update(toUpdate, tideTable)
}

// DeleteDiveDay implementa DeleteDiveDayPort.
type DeleteDiveDay struct {
	DiveDays driven.DiveDay
}

var _ driving.DeleteDiveDayPort = (*DeleteDiveDay)(nil)

func NewDeleteDiveDay(diveDays driven.DiveDay) *DeleteDiveDay {
	return &DeleteDiveDay{DiveDays: diveDays}
}

func (u *DeleteDiveDay) DeleteDiveDay(id int) error {
	if _, err := u.DiveDays.FindByID(id); err != nil {
		return err
	}

	inUse, err := u.DiveDays.HasFishingRecords(id)
	if err != nil {
		return err
	}
	if inUse {
		return errs.NewInUse(errs.ResourceDiveDay, id)
	}
	return u.DiveDays.DeleteByID(id)
}

// SearchDiveDayByID implementa SearchDiveDayByIdPort.
type SearchDiveDayByID struct {
	DiveDays       driven.DiveDay
	WindConditions driving.GetDeepDiveByDaysPort
}

var _ driving.SearchDiveDayByIdPort = (*SearchDiveDayByID)(nil)

func NewSearchDiveDayByID(diveDays driven.DiveDay, windConditions driving.GetDeepDiveByDaysPort) *SearchDiveDayByID {
	return &SearchDiveDayByID{DiveDays: diveDays, WindConditions: windConditions}
}

func (u *SearchDiveDayByID) FindByID(idDiveDay int) (model.DiveDayModel, error) {
	base, err := u.DiveDays.FindByID(idDiveDay)
	if err != nil {
		return model.DiveDayModel{}, err
	}
	if base.IDWindguru == nil {
		return model.DiveDayModel{}, invalidWindData()
	}

	page, err := u.WindConditions.GetDeepDiveDataByDays(model.GetDataWeekRequestModel{
		Page:       intPtr(0),
		Size:       intPtr(14),
		IDWindguru: base.IDWindguru,
		FromYear:   intPtr(base.Year),
		FromMonth:  intPtr(base.Month),
		FromDay:    intPtr(base.Day),
		ToYear:     intPtr(base.Year),
		ToMonth:    intPtr(base.Month),
		ToDay:      intPtr(base.Day),
	})
	if err != nil {
		return model.DiveDayModel{}, err
	}

	base.WindConditions = page.Content
	return base, nil
}

// SearchDiveDaysByFilters implementa SearchDiveDaisByFiltersPort.
type SearchDiveDaysByFilters struct {
	DiveDays driven.DiveDay
}

var _ driving.SearchDiveDaisByFiltersPort = (*SearchDiveDaysByFilters)(nil)

func NewSearchDiveDaysByFilters(diveDays driven.DiveDay) *SearchDiveDaysByFilters {
	return &SearchDiveDaysByFilters{DiveDays: diveDays}
}

func (u *SearchDiveDaysByFilters) FindByFilters(zona string, page model.PageRequest) (model.Page[model.DiveDayDetailsModel], error) {
	result, err := u.DiveDays.FindByFilters(zona, page)
	if err != nil {
		return model.Page[model.DiveDayDetailsModel]{}, err
	}
	if result.Content == nil {
		return emptyPage[model.DiveDayDetailsModel](page), nil
	}
	return result, nil
}

// SearchDiveDaysByYear implementa SearchDiveDaysByYearPort.
type SearchDiveDaysByYear struct {
	DiveDays driven.DiveDay
}

var _ driving.SearchDiveDaysByYearPort = (*SearchDiveDaysByYear)(nil)

func NewSearchDiveDaysByYear(diveDays driven.DiveDay) *SearchDiveDaysByYear {
	return &SearchDiveDaysByYear{DiveDays: diveDays}
}

func (u *SearchDiveDaysByYear) FindByYear(year int) ([]model.DiveDayDetailsModel, error) {
	result, err := u.DiveDays.FindByYear(year)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return []model.DiveDayDetailsModel{}, nil
	}
	return result, nil
}
