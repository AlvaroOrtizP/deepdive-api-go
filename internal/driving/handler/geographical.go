package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) GetGeographicalLocation(w http.ResponseWriter, _ *http.Request) {
	items, err := s.SearchAllGeographicalUC.FindAll()
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.GeographicalLocations(items))
}

func (s *Server) CreateGeographicalLocation(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InCreateGeographicalLocationRequest](r, "site", "name")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	id, err := s.CreateGeographicalUC.CreateGeographicalLocation(model.GeographicalLocationModel{
		IDWindguru: req.IdWindguru, Latitude: req.Latitude, Longitude: req.Longitude, Name: req.Name, Site: req.Site, Zoom: req.Zoom,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, id)
}

func (s *Server) EditGeographicalLocation(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InEditGeographicalLocationRequest](r, "id", "site", "name")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	id, err := s.EditGeographicalUC.EditGeographicalLocation(model.GeographicalLocationModel{
		ID: &req.Id, IDWindguru: req.IdWindguru, Latitude: req.Latitude, Longitude: req.Longitude, Name: req.Name, Site: req.Site, Zoom: req.Zoom,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, id)
}

func (s *Server) DeleteGeographicalLocation(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[api.InDeleteGeographicalLocationRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	if req.Id == nil {
		apierr.BadRequest(w, "")
		return
	}
	if err := s.DeleteGeographicalUC.DeleteGeographicalLocation(*req.Id); err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, *req.Id)
}
