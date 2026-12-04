package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) CreateFishing(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[api.InCreateFishingRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	_, err = s.CreateFishingUC.CreateFishing(model.FishingModel{
		FishID:       req.FishId,
		Caught:       req.Caught,
		Name:         req.Name,
		Site:         req.Site,
		Notes:        req.Notes,
		Weight:       req.Weight,
		Latitude:     req.Latitude,
		Longitude:    req.Longitude,
		LatitudeImg:  req.LatitudeImg,
		LongitudeImg: req.LongitudeImg,
		IDDiveDay:    req.IdDiveDay,
		SightingTime: req.SightingTime,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	// Java devuelve el idDiveDay del request, no el id de la pesca creada.
	writeJSON(w, http.StatusCreated, req.IdDiveDay)
}

func (s *Server) GetFishingById(w http.ResponseWriter, _ *http.Request, id int) {
	res, err := s.GetFishingUC.GetFishingByID(id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.FishingDetails(res))
}

func (s *Server) EditFishing(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InEditFishingRequest](r,
		"fishingId", "fishId", "weight", "latitude", "longitude",
		"latitudeImg", "longitudeImg", "idDiveDay")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	_, err = s.EditFishingUC.EditFishing(model.InEditFishingModel{
		Caught:       req.Caught,
		Date:         req.Date,
		FishID:       &req.FishId,
		FishingID:    &req.FishingId,
		IDDiveDay:    &req.IdDiveDay,
		Latitude:     &req.Latitude,
		LatitudeImg:  &req.LatitudeImg,
		Longitude:    &req.Longitude,
		LongitudeImg: &req.LongitudeImg,
		Name:         req.Name,
		Notes:        req.Notes,
		SightingTime: req.SightingTime,
		Site:         req.Site,
		Weight:       &req.Weight,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, req.IdDiveDay)
}

func (s *Server) DeleteFishing(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[api.InDeleteFishingRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	if req.FishingId == nil {
		apierr.BadRequest(w, "")
		return
	}
	if err := s.DeleteFishingUC.DeleteFishingByID(*req.FishingId); err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, *req.FishingId)
}
