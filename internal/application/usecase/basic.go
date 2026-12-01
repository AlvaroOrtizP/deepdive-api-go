package usecase

import (
	"mime/multipart"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// GetBaits implementa GetBaitsPort.
type GetBaits struct {
	Baits driven.Bait
}

var _ driving.GetBaitsPort = (*GetBaits)(nil)

func NewGetBaits(baits driven.Bait) *GetBaits { return &GetBaits{Baits: baits} }

func (u *GetBaits) GetAllBaits() ([]model.BaitModel, error) {
	return u.Baits.GetAllBaits()
}

// CreateConfiguration implementa CreateConfigurationPort.
type CreateConfiguration struct {
	Configurations driven.Configuration
}

var _ driving.CreateConfigurationPort = (*CreateConfiguration)(nil)

func NewCreateConfiguration(configurations driven.Configuration) *CreateConfiguration {
	return &CreateConfiguration{Configurations: configurations}
}

func (u *CreateConfiguration) CreateConfiguration(configuration model.ConfigurationModel) (model.ConfigurationModel, error) {
	return u.Configurations.Save(configuration)
}

// UpdateConfiguration implementa UpdateConfigurationPort.
type UpdateConfiguration struct {
	Configurations driven.Configuration
}

var _ driving.UpdateConfigurationPort = (*UpdateConfiguration)(nil)

func NewUpdateConfiguration(configurations driven.Configuration) *UpdateConfiguration {
	return &UpdateConfiguration{Configurations: configurations}
}

func (u *UpdateConfiguration) UpdateConfiguration(id int, configuration model.ConfigurationModel) (model.ConfigurationModel, error) {
	return u.Configurations.Update(id, configuration)
}

// DeleteConfiguration implementa DeleteConfigurationPort.
type DeleteConfiguration struct {
	Configurations driven.Configuration
}

var _ driving.DeleteConfigurationPort = (*DeleteConfiguration)(nil)

func NewDeleteConfiguration(configurations driven.Configuration) *DeleteConfiguration {
	return &DeleteConfiguration{Configurations: configurations}
}

func (u *DeleteConfiguration) DeleteConfiguration(id int) error {
	configuration, err := u.Configurations.GetByID(id)
	if err != nil {
		return err
	}

	inUse, err := u.Configurations.HasDiveOrFishingDayRecords(idValue(configuration.IDWindguru))
	if err != nil {
		return err
	}
	if inUse {
		return errs.NewInUse(errs.ResourceConfiguration, id)
	}

	return u.Configurations.DeleteByID(id)
}

// GetConfigurationList implementa GetConfigurationListPort.
type GetConfigurationList struct {
	Configurations driven.Configuration
}

var _ driving.GetConfigurationListPort = (*GetConfigurationList)(nil)

func NewGetConfigurationList(configurations driven.Configuration) *GetConfigurationList {
	return &GetConfigurationList{Configurations: configurations}
}

func (u *GetConfigurationList) GetConfigurationList() ([]model.ConfigurationModel, error) {
	return u.Configurations.GetAllConfigurationList()
}

// GetConfigurationPaginated implementa GetConfigurationPaginatedPort.
type GetConfigurationPaginated struct {
	Configurations driven.Configuration
}

var _ driving.GetConfigurationPaginatedPort = (*GetConfigurationPaginated)(nil)

func NewGetConfigurationPaginated(configurations driven.Configuration) *GetConfigurationPaginated {
	return &GetConfigurationPaginated{Configurations: configurations}
}

func (u *GetConfigurationPaginated) GetConfigurationPaginated(page model.PageRequest) (model.Page[model.ConfigurationModel], error) {
	return u.Configurations.FindAll(page)
}

const defaultZoom = 16.5

func withDefaultZoom(location model.GeographicalLocationModel) model.GeographicalLocationModel {
	if location.Zoom == nil {
		zoom := defaultZoom
		location.Zoom = &zoom
	}
	return location
}

// CreateGeographicalLocation implementa CreateGeographicalLocationPort.
type CreateGeographicalLocation struct {
	Locations driven.GeographicalLocation
}

var _ driving.CreateGeographicalLocationPort = (*CreateGeographicalLocation)(nil)

func NewCreateGeographicalLocation(locations driven.GeographicalLocation) *CreateGeographicalLocation {
	return &CreateGeographicalLocation{Locations: locations}
}

func (u *CreateGeographicalLocation) CreateGeographicalLocation(location model.GeographicalLocationModel) (int, error) {
	saved, err := u.Locations.Save(withDefaultZoom(location))
	if err != nil {
		return 0, err
	}
	return idValue(saved.ID), nil
}

// EditGeographicalLocation implementa EditGeographicalLocationPort.
type EditGeographicalLocation struct {
	Locations driven.GeographicalLocation
}

var _ driving.EditGeographicalLocationPort = (*EditGeographicalLocation)(nil)

func NewEditGeographicalLocation(locations driven.GeographicalLocation) *EditGeographicalLocation {
	return &EditGeographicalLocation{Locations: locations}
}

func (u *EditGeographicalLocation) EditGeographicalLocation(location model.GeographicalLocationModel) (int, error) {
	if _, err := u.Locations.FindByID(idValue(location.ID)); err != nil {
		return 0, err
	}
	saved, err := u.Locations.Save(withDefaultZoom(location))
	if err != nil {
		return 0, err
	}
	return idValue(saved.ID), nil
}

// DeleteGeographicalLocation implementa DeleteGeographicalLocationPort.
type DeleteGeographicalLocation struct {
	Locations driven.GeographicalLocation
}

var _ driving.DeleteGeographicalLocationPort = (*DeleteGeographicalLocation)(nil)

func NewDeleteGeographicalLocation(locations driven.GeographicalLocation) *DeleteGeographicalLocation {
	return &DeleteGeographicalLocation{Locations: locations}
}

func (u *DeleteGeographicalLocation) DeleteGeographicalLocation(id int) error {
	return u.Locations.DeleteByID(id)
}

// SearchAllGeographical implementa SearchAllGeographicalPort.
type SearchAllGeographical struct {
	Locations driven.GeographicalLocation
}

var _ driving.SearchAllGeographicalPort = (*SearchAllGeographical)(nil)

func NewSearchAllGeographical(locations driven.GeographicalLocation) *SearchAllGeographical {
	return &SearchAllGeographical{Locations: locations}
}

func (u *SearchAllGeographical) FindAll() ([]model.GeographicalLocationModel, error) {
	return u.Locations.FindAll()
}

// SearchGeographicalByFilters implementa SearchGeographicalByFiltersPort.
type SearchGeographicalByFilters struct {
	Locations driven.GeographicalLocation
}

var _ driving.SearchGeographicalByFiltersPort = (*SearchGeographicalByFilters)(nil)

func NewSearchGeographicalByFilters(locations driven.GeographicalLocation) *SearchGeographicalByFilters {
	return &SearchGeographicalByFilters{Locations: locations}
}

func (u *SearchGeographicalByFilters) FindByNameAndSite(name, site string) (*model.GeographicalLocationModel, error) {
	location, err := u.Locations.FindByNameAndSite(name, site)
	if err != nil {
		return nil, err
	}
	if location == nil {
		return nil, notFound("Geographical location not found")
	}
	return location, nil
}

// SearchGeographicalByID implementa SearchGeographicalByIdPort.
type SearchGeographicalByID struct {
	Locations driven.GeographicalLocation
}

var _ driving.SearchGeographicalByIdPort = (*SearchGeographicalByID)(nil)

func NewSearchGeographicalByID(locations driven.GeographicalLocation) *SearchGeographicalByID {
	return &SearchGeographicalByID{Locations: locations}
}

func (u *SearchGeographicalByID) FindByID(id int) (*model.GeographicalLocationModel, error) {
	location, err := u.Locations.FindByID(id)
	if err != nil {
		return nil, err
	}
	return &location, nil
}

// GetTideTableByID implementa GetTideTableByIdPort.
type GetTideTableByID struct {
	TideTables driven.TideTable
}

var _ driving.GetTideTableByIdPort = (*GetTideTableByID)(nil)

func NewGetTideTableByID(tideTables driven.TideTable) *GetTideTableByID {
	return &GetTideTableByID{TideTables: tideTables}
}

func (u *GetTideTableByID) FindByID(id model.TideTableIDModel) (model.TideTableModel, error) {
	return u.TideTables.FindByID(id)
}

// UploadImage implementa UploadImagePort.
type UploadImage struct {
	Storage driven.SupabaseStorage
}

var _ driving.UploadImagePort = (*UploadImage)(nil)

func NewUploadImage(storage driven.SupabaseStorage) *UploadImage {
	return &UploadImage{Storage: storage}
}

func (u *UploadImage) UploadImage(file *multipart.FileHeader, imageType, name string) (string, error) {
	return u.Storage.UploadImage(file, imageType, name)
}

// GetDeepDiveByDays implementa GetDeepDiveByDaysPort.
type GetDeepDiveByDays struct {
	WindConditions driven.WindConditionsDatasource
}

var _ driving.GetDeepDiveByDaysPort = (*GetDeepDiveByDays)(nil)

func NewGetDeepDiveByDays(windConditions driven.WindConditionsDatasource) *GetDeepDiveByDays {
	return &GetDeepDiveByDays{WindConditions: windConditions}
}

func (u *GetDeepDiveByDays) GetDeepDiveDataByDays(input model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error) {
	if !validWeekInput(input) {
		return model.Page[model.WindConditionsModel]{}, invalidWindData()
	}
	return u.WindConditions.GetDeepDiveDataByDays(input, false)
}

func validWeekInput(input model.GetDataWeekRequestModel) bool {
	if input.Page == nil || *input.Page < 0 || input.Size == nil || *input.Size < 0 {
		return false
	}
	if input.IDWindguru == nil {
		return false
	}
	if input.FromYear == nil || *input.FromYear < 0 {
		return false
	}
	if input.FromMonth == nil || *input.FromMonth < 0 || *input.FromMonth > 12 {
		return false
	}
	if input.FromDay == nil || *input.FromDay < 0 || *input.FromDay > 31 {
		return false
	}
	if input.ToYear == nil || *input.ToYear < 0 {
		return false
	}
	if input.ToMonth == nil || *input.ToMonth < 0 || *input.ToMonth > 12 {
		return false
	}
	if input.ToDay == nil || *input.ToDay < 0 || *input.ToDay > 31 {
		return false
	}
	return true
}

func idValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}
