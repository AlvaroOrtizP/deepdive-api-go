package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) GetConfigurationList(w http.ResponseWriter, _ *http.Request) {
	items, err := s.GetConfigurationListUC.GetConfigurationList()
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.Configurations(items))
}

func (s *Server) ConfigurationListGet(w http.ResponseWriter, _ *http.Request, params api.ConfigurationListGetParams) {
	page, size, sortDirection, sortBy := 0, 10, "asc", "id"
	if params.Page != nil {
		page = *params.Page
	}
	if params.Size != nil {
		size = *params.Size
	}
	if params.SortDirection != nil {
		sortDirection = *params.SortDirection
	}
	if params.SortBy != nil {
		sortBy = *params.SortBy
	}
	res, err := s.GetConfigurationPaginatedUC.GetConfigurationPaginated(model.PageRequest{Page: page, Size: size, SortDirection: sortDirection, SortBy: sortBy})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.PageConfigurations(res))
}

func (s *Server) CreateConfiguration(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[api.InCreateConfigurationRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	// required: active. But Go bool always present; Java accepted missing as false (Q7). No extra validation.
	created, err := s.CreateConfigurationUC.CreateConfiguration(model.ConfigurationModel{Active: req.Active, IDAemet: req.IdAemet, IDWindguru: req.IdWindguru})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, mapper.Configuration(created))
}

func (s *Server) UpdateConfiguration(w http.ResponseWriter, r *http.Request, id int) {
	req, err := decodeJSON[api.InUpdateConfigurationRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	updated, err := s.UpdateConfigurationUC.UpdateConfiguration(id, model.ConfigurationModel{Active: req.Active, IDAemet: req.IdAemet, IDWindguru: req.IdWindguru})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.Configuration(updated))
}

func (s *Server) DeleteConfiguration(w http.ResponseWriter, _ *http.Request, id int) {
	if err := s.DeleteConfigurationUC.DeleteConfiguration(id); err != nil {
		apierr.Write(w, err)
		return
	}
	writeEmpty(w, http.StatusOK)
}
