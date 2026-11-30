// Package model contiene los records del dominio portados desde Java. Los
// enums se representan como int y los double del contrato como float64.
package model

// BaitModel representa un cebo disponible.
type BaitModel struct {
	ID   *int
	Name *string
}

// ConfigurationModel representa la configuración de un sitio.
type ConfigurationModel struct {
	Active     bool
	ID         *int
	IDAemet    *string
	IDWindguru *int
}

// InCreateConfigurationModel es la entrada para crear configuración.
type InCreateConfigurationModel = ConfigurationModel

// InUpdateConfigurationModel es la entrada para actualizar configuración.
type InUpdateConfigurationModel = ConfigurationModel

// GeographicalLocationModel representa una zona geográfica.
type GeographicalLocationModel struct {
	ID         *int
	IDWindguru *int
	Latitude   *float64
	Longitude  *float64
	Name       string
	Site       string
	Zoom       *float64
}

// InCreateGeographicalLocationModel es la entrada para crear una zona.
type InCreateGeographicalLocationModel = GeographicalLocationModel

// InEditGeographicalLocationModel es la entrada para editar una zona.
type InEditGeographicalLocationModel = GeographicalLocationModel

// FishingLocationModel representa latitud y longitud de un avistamiento.
type FishingLocationModel struct {
	Latitude  *float64
	Longitude *float64
}

// TideTableModel representa la tabla de mareas de un día.
type TideTableModel struct {
	AfternoonHighTideHeight *string
	AfternoonHighTideTime   *string
	AfternoonLowTideHeight  *string
	AfternoonLowTideTime    *string
	Coefficient0H           *int
	Coefficient12H          *int
	Day                     *int
	Month                   *int
	MoonPhase               *int
	MorningHighTideHeight   *string
	MorningHighTideTime     *string
	MorningLowTideHeight    *string
	MorningLowTideTime      *string
	Site                    *int
	Year                    *int
}

// FishDates agrupa los campos de fecha opcionales de una especie.
type FishDates struct {
	FirstSighting    *string
	FirstLast        *string
	StartSeason      *string
	EndSeason        *string
	FirstLifeWarning *string
}

// FishModel representa una especie y sus fechas de avistamiento/veda.
type FishModel struct {
	ID   *int
	Name string
	Site string
	FishDates
}

// InCreateFishModel es la entrada para crear una especie.
type InCreateFishModel struct {
	Name string
	Site string
	FishDates
}

// InEditFishModel es la entrada para editar una especie.
type InEditFishModel struct {
	ID   int
	Name string
	Site string
	FishDates
}

// FishingModel representa una pesca asociada a un dive day.
type FishingModel struct {
	Caught       *bool
	FishID       *int
	ID           *int
	Latitude     *float64
	LatitudeImg  *float64
	Longitude    *float64
	LongitudeImg *float64
	Name         *string
	NameFish     *string
	Notes        *string
	SightingTime *string
	Site         *string
	Weight       *float64
}

// InCreateFishingModel es la entrada para crear una pesca.
type InCreateFishingModel = FishingModel

// InEditFishingModel es la entrada para editar una pesca.
type InEditFishingModel struct {
	Caught       *bool
	Date         *string
	FishID       int
	FishingID    int
	IDDiveDay    int
	Latitude     float64
	LatitudeImg  float64
	Longitude    float64
	LongitudeImg float64
	Name         *string
	Notes        *string
	SightingTime *string
	Site         *string
	Weight       float64
}

// InDeleteFishingModel es la entrada para borrar una pesca.
type InDeleteFishingModel struct {
	FishingID *int
}

// FishingDayModel representa un día de pesca.
type FishingDayModel struct {
	Assessment           int
	Beginning            string
	Day                  int
	End                  string
	FishingDayID         *int
	FishingLocationType  string
	IDGeographicLocation int
	Month                int
	Notes                *string
	Year                 int
}

// InCreateFishingDayModel es la entrada para crear un día de pesca.
type InCreateFishingDayModel = FishingDayModel

// FishingDayCatchModel representa una captura de un día de pesca.
type FishingDayCatchModel struct {
	Bait                   *string
	Caught                 *bool
	FishID                 int
	GeographicalLocationID *int
	ID                     *int
	IDBait                 int
	IDFishingDay           int
	Latitude               float64
	LatitudeImg            float64
	Longitude              float64
	LongitudeImg           float64
	Name                   *string
	Notes                  string
	SightingTime           string
	Weight                 *float64
}

// InCreateFishingDayCatchModel es la entrada para crear una captura.
type InCreateFishingDayCatchModel = FishingDayCatchModel

// InEditFishingDayCatchModel es la entrada para editar una captura.
type InEditFishingDayCatchModel struct {
	Caught            *bool
	FishID            int
	IDBait            int
	IDFishingDayCatch int
	Latitude          float64
	LatitudeImg       float64
	Longitude         float64
	LongitudeImg      float64
	Notes             string
	SightingTime      string
	Weight            *float64
}

// InDeleteFishingDayCatchModel es la entrada para borrar una captura.
type InDeleteFishingDayCatchModel struct {
	FishingDayCatchID int
}

// DiveDayModel representa un día de buceo.
type DiveDayModel struct {
	Assessment           int
	Beginning            string
	Day                  int
	DiveDayID            *int
	End                  string
	FishGrass            int
	IDGeographicLocation int
	IDWindguru           *int
	Jellyfish            int
	Month                int
	Notes                *string
	PresencePlastic      int
	SeaBackground        int
	Visibility           int
	Year                 int
}

// InCreateDailyDivingModel es la entrada para crear un día de buceo.
type InCreateDailyDivingModel = DiveDayModel

// InUpdateDailyDivingModel es la entrada para actualizar un día de buceo.
type InUpdateDailyDivingModel = DiveDayModel

// WindConditionsModel representa una fila de condiciones de viento.
type WindConditionsModel struct {
	ConditionCode        *int
	ConditionDescription *string
	Day                  *int
	DayOfYear            *int
	EarthTemperature     *int
	GustsOfWind          *int
	Month                *int
	Site                 *string
	TimeOfDay            *int
	WaterTemperature     *string
	WaveDirection        *string
	WaveDirectionNM      *string
	WaveHeight           *string
	WavePeriod           *int
	Wind                 *int
	WindDirection        *int
	WindDirectionNM      *string
	Year                 *int
}

// WindConditionsAverageModel representa la media semanal de condiciones.
type WindConditionsAverageModel struct {
	Category            *string
	Day                 *int
	DayOfYear           *int
	Description         *string
	F                   *int
	IDWindguru          *int
	MaxEarthTemperature *int
	MaxGustsOfWind      *float64
	MaxWaterTemperature *string
	MaxWaveHeight       *float64
	MaxWavePeriod       *int
	MaxWinter           *int
	MinEarthTemperature *int
	MinGustsOfWind      *float64
	MinWaterTemperature *string
	MinWaveHeight       *float64
	MinWavePeriod       *int
	MinWinter           *int
	Month               *int
	TimeOfDay           *int
	WaveDirection       *int
	WindDirection       *float64
	Year                *int
}

// GetDataWeekRequestModel representa los filtros de la semana de viento.
type GetDataWeekRequestModel struct {
	FromDay    *int
	FromMonth  *int
	FromYear   *int
	IDWindguru *int
	Page       *int
	Size       *int
	ToDay      *int
	ToMonth    *int
	ToYear     *int
}

// PaginationModel representa la paginación devuelta por el API.
type PaginationModel struct {
	IsEmpty          *bool
	IsFirst          *bool
	IsLast           *bool
	Number           *int
	NumberOfElements *int
	Size             *int
	TotalElements    *int
	TotalPages       *int
}

// PageModel[T] representa una página genérica de resultados.
type PageModel[T any] struct {
	Content       *[]T
	Number        *int
	Size          *int
	TotalElements *int
	TotalPages    *int
}

// GetFishDetailsModel representa el detalle de una especie.
type GetFishDetailsModel struct {
	FirstLast     *string
	FirstSighting *string
	FishingList   *[]FishingLocationModel
	ID            *int
	Name          *string
}

// GetFishModel representa una especie en el listado.
type GetFishModel struct {
	EndSeason        *string
	FirstLast        *string
	FirstLifeWarning *string
	FirstSighting    *string
	ID               *int
	Name             *string
	Site             *string
	StartSeason      *string
}

// PageRequest porta Pageable: página, tamaño y ordenación.
type PageRequest struct {
	Page          int
	Size          int
	SortBy        string
	SortDirection string
}

// Page[T] porta Page<T> de Spring Data.
type Page[T any] struct {
	Content       []T
	Number        int
	Size          int
	TotalElements int
	TotalPages    int
}

// RegisterFishSightingInput es la entrada de RegisterFishSightingPort.
type RegisterFishSightingInput struct {
	FishID int
	Date   string
}

// FishSightingModel representa un avistamiento de una especie.
type FishSightingModel struct {
	ID           *int
	FishID       int
	SightingDate string
}

// TideTableIDModel es la clave compuesta de una tabla de mareas.
type TideTableIDModel struct {
	Day        int
	Month      int
	Year       int
	IDWindguru int
}

// DiveDayDetailsModel es el día de buceo completo devuelto por los puertos.
type DiveDayDetailsModel struct {
	Assessment                   int
	Beginning                    string
	Day                          int
	DiveDayID                    *int
	End                          string
	FishGrass                    int
	FishingList                  []FishingModel
	GeographicalLocationResponse *GeographicalLocationModel
	Jellyfish                    int
	Month                        int
	Notes                        *string
	PresencePlastic              int
	SeaBackground                int
	TideTableResponse            *TideTableModel
	Visibility                   int
	WindConditionsList           []WindConditionsModel
	Year                         int
}

// FishDetailsModel es el detalle de una especie con sus pescas.
type FishDetailsModel struct {
	Caught           *bool
	EndSeason        *string
	FirstLast        *string
	FirstLifeWarning *string
	FirstSighting    *string
	FishID           *int
	GeographieID     *int
	GeographieName   *string
	GeographieSite   *string
	ID               *int
	Latitude         *float64
	LatitudeImg      *float64
	Longitude        *float64
	LongitudeImg     *float64
	Name             *string
	Notes            *string
	SightingTime     *string
	Site             *string
	StartSeason      *string
	Weight           *float64
}

// FishingDetailsModel es el detalle de una pesca.
type FishingDetailsModel = FishDetailsModel

// FishingDayDetailsModel es el día de pesca completo devuelto por los puertos.
type FishingDayDetailsModel struct {
	Assessment                   int
	Beginning                    string
	Catches                      []FishingDayCatchModel
	Day                          int
	End                          string
	FishingDayID                 *int
	FishingLocationType          string
	GeographicalLocationResponse *GeographicalLocationModel
	Month                        int
	Notes                        *string
	TideTableResponse            *TideTableModel
	WindConditionsList           []WindConditionsModel
	Year                         int
}
