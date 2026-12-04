// Package handler implementa la interfaz de servidor generada desde el
// contrato OpenAPI. Es el equivalente Go de los @RestController de Spring.
package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/port/driving"
)

const version = "1.0.2"

// Server implementa api.ServerInterface. Incrusta api.Unimplemented para que
// las operaciones aún no portadas respondan 501 (decisión D10 del plan).
type Server struct {
	api.Unimplemented

	BaitsUC                     driving.GetBaitsPort
	CreateConfigurationUC       driving.CreateConfigurationPort
	DeleteConfigurationUC       driving.DeleteConfigurationPort
	GetConfigurationListUC      driving.GetConfigurationListPort
	GetConfigurationPaginatedUC driving.GetConfigurationPaginatedPort
	UpdateConfigurationUC       driving.UpdateConfigurationPort
	CreateDiveDayUC             driving.CreateDiveDayPort
	DeleteDiveDayUC             driving.DeleteDiveDayPort
	SearchDiveDaysByFiltersUC   driving.SearchDiveDaisByFiltersPort
	SearchDiveDayByIDUC         driving.SearchDiveDayByIdPort
	SearchDiveDaysByYearUC      driving.SearchDiveDaysByYearPort
	UpdateDiveDayUC             driving.UpdateDiveDayPort
	CreateFishUC                driving.CreateFishPort
	EditFishUC                  driving.EditFishPort
	GetFishDetailsUC            driving.GetFishDetailsPort
	GetFishListUC               driving.GetFishListPort
	CreateFishingUC             driving.CreateFishingPort
	DeleteFishingUC             driving.DeleteFishingPort
	EditFishingUC               driving.EditFishingPort
	GetFishingUC                driving.GetFishingPort
	CreateFishingDayUC          driving.CreateFishingDayPort
	CreateFishingDayCatchUC     driving.CreateFishingDayCatchPort
	DeleteFishingDayCatchUC     driving.DeleteFishingDayCatchPort
	DeleteFishingDayUC          driving.DeleteFishingDayPort
	EditFishingDayCatchUC       driving.EditFishingDayCatchPort
	GetFishingDayCatchUC        driving.GetFishingDayCatchPort
	GetFishingDayUC             driving.GetFishingDayPort
	SearchFishingDaysByFilterUC driving.SearchFishingDaysByFiltersPort
	SearchFishingDaysByYearUC   driving.SearchFishingDaysByYearPort
	CreateGeographicalUC        driving.CreateGeographicalLocationPort
	DeleteGeographicalUC        driving.DeleteGeographicalLocationPort
	EditGeographicalUC          driving.EditGeographicalLocationPort
	SearchAllGeographicalUC     driving.SearchAllGeographicalPort
	GetWindByDaysUC             driving.GetDeepDiveByDaysPort
}

var _ api.ServerInterface = (*Server)(nil)

// NewServer construye el servidor HTTP con sus dependencias.
func NewServer() *Server {
	return &Server{}
}

// HealthCheck responde 200 sin cuerpo, igual que el baseline Java.
func (s *Server) HealthCheck(w http.ResponseWriter, _ *http.Request) {
	writeEmpty(w, http.StatusOK)
}

// GetVersion responde el texto de versión. No está en el contrato congelado:
// es una de las 6 rutas añadidas por el API Java fuera del swagger.
func (s *Server) GetVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, version)
}
