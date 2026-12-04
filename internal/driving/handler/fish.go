package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) GetFishList(w http.ResponseWriter, _ *http.Request) {
	items, err := s.GetFishListUC.GetAllFishList()
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.FishList(items))
}

func (s *Server) CreateFish(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InCreateFishRequest](r, "name", "site")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	created, err := s.CreateFishUC.CreateFish(model.FishModel{
		Name: req.Name,
		Site: req.Site,
		FishDates: model.FishDates{
			FirstSighting:    req.FirstSighting,
			FirstLast:        req.FirstLast,
			StartSeason:      req.StartSeason,
			EndSeason:        req.EndSeason,
			FirstLifeWarning: req.FirstLifeWarning,
		},
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created.ID)
}

func (s *Server) EditFish(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InEditFishRequest](r, "id", "name", "site")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	id, err := s.EditFishUC.EditFish(model.FishModel{
		ID:   &req.Id,
		Name: req.Name,
		Site: req.Site,
		FishDates: model.FishDates{
			FirstSighting:    req.FirstSighting,
			FirstLast:        req.FirstLast,
			StartSeason:      req.StartSeason,
			EndSeason:        req.EndSeason,
			FirstLifeWarning: req.FirstLifeWarning,
		},
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, id)
}

func (s *Server) GetFishDetails(w http.ResponseWriter, _ *http.Request, id int) {
	res, err := s.GetFishDetailsUC.GetFishDetailsByID(id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.FishDetails(res))
}
