// Package driving define los 40 puertos de entrada del dominio.
// Se corresponden con las interfaces de ports/driving del proyecto Java.
package driving

import (
	"mime/multipart"

	"deepdive-api/internal/application/domain/model"
)

// RegisterFishSightingPort registra un avistamiento y recalcula fechas.
type RegisterFishSightingPort interface {
	RegisterSighting(input model.RegisterFishSightingInput) error
}

// UploadImagePort sube una imagen al almacenamiento externo.
type UploadImagePort interface {
	UploadImage(file *multipart.FileHeader, imageType string, name string) (string, error)
}

// GetBaitsPort devuelve todos los cebos.
type GetBaitsPort interface {
	GetAllBaits() ([]model.BaitModel, error)
}

// CreateConfigurationPort crea una configuración.
type CreateConfigurationPort interface {
	CreateConfiguration(configuration model.ConfigurationModel) (model.ConfigurationModel, error)
}

// DeleteConfigurationPort borra una configuración por id.
type DeleteConfigurationPort interface {
	DeleteConfiguration(id int) error
}

// GetConfigurationListPort devuelve todas las configuraciones.
type GetConfigurationListPort interface {
	GetConfigurationList() ([]model.ConfigurationModel, error)
}

// GetConfigurationPaginatedPort devuelve una página de configuraciones.
type GetConfigurationPaginatedPort interface {
	GetConfigurationPaginated(page model.PageRequest) (model.Page[model.ConfigurationModel], error)
}

// UpdateConfigurationPort actualiza una configuración.
type UpdateConfigurationPort interface {
	UpdateConfiguration(id int, configuration model.ConfigurationModel) (model.ConfigurationModel, error)
}

// CreateDiveDayPort crea un día de buceo.
type CreateDiveDayPort interface {
	CreateDiveDay(input model.InCreateDailyDivingModel) (int, error)
}

// DeleteDiveDayPort borra un día de buceo.
type DeleteDiveDayPort interface {
	DeleteDiveDay(id int) error
}

// SearchDiveDaisByFiltersPort busca días de buceo por zona. El nombre conserva
// el typo "Dais" del código Java para mantener la correspondencia exacta.
type SearchDiveDaisByFiltersPort interface {
	FindByFilters(zona string, page model.PageRequest) (model.Page[model.DiveDayDetailsModel], error)
}

// SearchDiveDayByIdPort devuelve un día de buceo por id.
type SearchDiveDayByIdPort interface {
	FindByID(idDiveDay int) (model.DiveDayModel, error)
}

// SearchDiveDaysByYearPort devuelve los días de buceo de un año.
type SearchDiveDaysByYearPort interface {
	FindByYear(year int) ([]model.DiveDayDetailsModel, error)
}

// UpdateDiveDayPort actualiza un día de buceo.
type UpdateDiveDayPort interface {
	UpdateDiveDay(input model.InUpdateDailyDivingModel) (int, error)
}

// CreateFishPort crea una especie.
type CreateFishPort interface {
	CreateFish(fish model.FishModel) (model.FishModel, error)
}

// EditFishPort edita una especie.
type EditFishPort interface {
	EditFish(fish model.FishModel) (int, error)
}

// GetFishDetailsPort devuelve el detalle de una especie.
type GetFishDetailsPort interface {
	GetFishDetailsByID(id int) (model.FishDetailsModel, error)
}

// GetFishListPort devuelve todas las especies.
type GetFishListPort interface {
	GetAllFishList() ([]model.FishModel, error)
}

// SearchFishPort devuelve una especie por id.
type SearchFishPort interface {
	GetFishByID(id int) (model.FishModel, error)
}

// CreateFishingPort crea una pesca.
type CreateFishingPort interface {
	CreateFishing(input model.FishingModel) (int, error)
}

// DeleteFishingPort borra una pesca por id.
type DeleteFishingPort interface {
	DeleteFishingByID(id int) error
}

// EditFishingPort edita una pesca.
type EditFishingPort interface {
	EditFishing(input model.InEditFishingModel) (int, error)
}

// GetFishingPort devuelve el detalle de una pesca.
type GetFishingPort interface {
	GetFishingByID(id int) (model.FishingDetailsModel, error)
}

// CreateFishingDayCatchPort crea una captura de día de pesca.
type CreateFishingDayCatchPort interface {
	CreateFishingDayCatch(input model.InCreateFishingDayCatchModel) (int, error)
}

// CreateFishingDayPort crea un día de pesca.
type CreateFishingDayPort interface {
	CreateFishingDay(input model.InCreateFishingDayModel) (int, error)
}

// DeleteFishingDayCatchPort borra una captura por id.
type DeleteFishingDayCatchPort interface {
	DeleteFishingDayCatchByID(id int) error
}

// DeleteFishingDayPort borra un día de pesca.
type DeleteFishingDayPort interface {
	DeleteFishingDay(id int) error
}

// EditFishingDayCatchPort edita una captura.
type EditFishingDayCatchPort interface {
	EditFishingDayCatch(input model.InEditFishingDayCatchModel) (int, error)
}

// GetFishingDayCatchPort devuelve una captura por id.
type GetFishingDayCatchPort interface {
	FindByID(id int) (model.FishingDayCatchModel, error)
}

// GetFishingDayPort devuelve un día de pesca por id.
type GetFishingDayPort interface {
	FindByID(id int) (model.FishingDayModel, error)
}

// SearchFishingDaysByFiltersPort busca días de pesca por zona.
type SearchFishingDaysByFiltersPort interface {
	FindByFilters(zona string, page model.PageRequest) (model.Page[model.FishingDayDetailsModel], error)
}

// SearchFishingDaysByYearPort devuelve los días de pesca de un año.
type SearchFishingDaysByYearPort interface {
	FindByYear(year int) ([]model.FishingDayDetailsModel, error)
}

// CreateGeographicalLocationPort crea una zona geográfica.
type CreateGeographicalLocationPort interface {
	CreateGeographicalLocation(model model.GeographicalLocationModel) (int, error)
}

// DeleteGeographicalLocationPort borra una zona geográfica.
type DeleteGeographicalLocationPort interface {
	DeleteGeographicalLocation(id int) error
}

// EditGeographicalLocationPort edita una zona geográfica.
type EditGeographicalLocationPort interface {
	EditGeographicalLocation(model model.GeographicalLocationModel) (int, error)
}

// SearchAllGeographicalPort devuelve todas las zonas geográficas.
type SearchAllGeographicalPort interface {
	FindAll() ([]model.GeographicalLocationModel, error)
}

// SearchGeographicalByFiltersPort busca una zona por nombre y sitio.
type SearchGeographicalByFiltersPort interface {
	FindByNameAndSite(name string, site string) (*model.GeographicalLocationModel, error)
}

// SearchGeographicalByIdPort devuelve una zona por id.
type SearchGeographicalByIdPort interface {
	FindByID(idGeographicLocation int) (*model.GeographicalLocationModel, error)
}

// GetTideTableByIdPort devuelve una tabla de mareas por clave compuesta.
type GetTideTableByIdPort interface {
	FindByID(id model.TideTableIDModel) (model.TideTableModel, error)
}

// GetDeepDiveByDaysPort devuelve una página de condiciones de viento.
type GetDeepDiveByDaysPort interface {
	GetDeepDiveDataByDays(input model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error)
}
