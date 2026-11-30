// Package driven define los 12 puertos de salida del dominio.
// Se corresponden con las interfaces de ports/driven del proyecto Java.
package driven

import (
	"mime/multipart"

	"deepdive-api/internal/application/domain/model"
)

// Bait accede al catálogo de cebos.
type Bait interface {
	GetAllBaits() ([]model.BaitModel, error)
	ExistsByID(id int) (bool, error)
}

// Configuration accede a la tabla de configuración.
type Configuration interface {
	GetAllConfigurationList() ([]model.ConfigurationModel, error)
	FindAll(page model.PageRequest) (model.Page[model.ConfigurationModel], error)
	GetByID(id int) (model.ConfigurationModel, error)
	Save(configuration model.ConfigurationModel) (model.ConfigurationModel, error)
	Update(id int, configuration model.ConfigurationModel) (model.ConfigurationModel, error)
	HasDiveOrFishingDayRecords(idWindguru int) (bool, error)
	DeleteByID(id int) error
}

// DiveDay accede a los días de buceo.
type DiveDay interface {
	FindByID(id int) (model.DiveDayModel, error)
	Save(input model.InCreateDailyDivingModel, tideTable model.TideTableModel) (int, error)
	Update(input model.InUpdateDailyDivingModel, tideTable model.TideTableModel) (int, error)
	FindByFilters(zona string, page model.PageRequest) (model.Page[model.DiveDayDetailsModel], error)
	FindByYear(year int) ([]model.DiveDayDetailsModel, error)
	HasFishingRecords(id int) (bool, error)
	DeleteByID(id int) error
}

// Fish accede a las especies.
type Fish interface {
	GetAllFishList() ([]model.FishModel, error)
	GetByID(id int) (model.FishModel, error)
	Update(fish model.FishModel) (model.FishModel, error)
	Save(fish model.FishModel) (model.FishModel, error)
	GetFishDetailsByID(id int) (model.FishDetailsModel, error)
	ExistsByNameAndSite(name string, site string) (bool, error)
}

// Fishing accede a las pescas de los días de buceo.
type Fishing interface {
	Save(input model.FishingModel) (int, error)
	GetByID(id int) (model.FishingDetailsModel, error)
	Update(existing model.FishingDetailsModel) (int, error)
	DeleteByID(id int) error
}

// FishingDayCatch accede a las capturas de los días de pesca.
type FishingDayCatch interface {
	Save(input model.FishingDayCatchModel) (int, error)
	FindByID(id int) (model.FishingDayCatchModel, error)
	Update(input model.FishingDayCatchModel) (int, error)
	DeleteByID(id int) error
}

// FishingDay accede a los días de pesca.
type FishingDay interface {
	FindByID(id int) (model.FishingDayModel, error)
	Save(input model.InCreateFishingDayModel, tideTable model.TideTableModel) (int, error)
	FindByFilters(zona string, page model.PageRequest) (model.Page[model.FishingDayDetailsModel], error)
	FindByYear(year int) ([]model.FishingDayDetailsModel, error)
	HasCatches(id int) (bool, error)
	DeleteByID(id int) error
}

// FishSighting accede a los avistamientos.
type FishSighting interface {
	Save(sighting model.FishSightingModel) (model.FishSightingModel, error)
	FindByFishIDOrderBySightingDateAsc(fishID int) ([]model.FishSightingModel, error)
	FindByFishIDAndSightingDate(fishID int, sightingDate string) (*model.FishSightingModel, error)
	DeleteByID(id int) error
}

// GeographicalLocation accede a las zonas geográficas.
type GeographicalLocation interface {
	FindByID(idGeograficLocation int) (model.GeographicalLocationModel, error)
	FindByNameAndSite(name string, site string) (*model.GeographicalLocationModel, error)
	FindAll() ([]model.GeographicalLocationModel, error)
	Save(location model.GeographicalLocationModel) (model.GeographicalLocationModel, error)
	DeleteByID(id int) error
}

// SupabaseStorage sube imágenes al almacenamiento externo.
type SupabaseStorage interface {
	UploadImage(file *multipart.FileHeader, imageType string, name string) (string, error)
}

// TideTable accede a las tablas de mareas.
type TideTable interface {
	FindByID(id model.TideTableIDModel) (model.TideTableModel, error)
}

// WindConditionsDatasource accede a las condiciones de viento.
type WindConditionsDatasource interface {
	GetDeepDiveDataByDays(input model.GetDataWeekRequestModel, onlyImpares bool) (model.Page[model.WindConditionsModel], error)
}
