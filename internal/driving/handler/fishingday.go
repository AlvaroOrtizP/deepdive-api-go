package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) CreateFishingDay(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InCreateFishingDayRequest](r,
		"day", "month", "year", "beginning", "end", "assessment",
		"idGeographicLocation", "fishingLocationType")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	id, err := s.CreateFishingDayUC.CreateFishingDay(model.InCreateFishingDayModel{
		Assessment:           int(req.Assessment),
		Beginning:            req.Beginning,
		Day:                  req.Day,
		End:                  req.End,
		FishingLocationType:  string(req.FishingLocationType),
		IDGeographicLocation: req.IdGeographicLocation,
		Month:                req.Month,
		Notes:                req.Notes,
		Year:                 req.Year,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, id)
}

func (s *Server) GetFishingDay(w http.ResponseWriter, _ *http.Request, id int) {
	res, err := s.GetFishingDayUC.FindByID(id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.FishingDayDetails(res))
}

func (s *Server) DeleteFishingDay(w http.ResponseWriter, _ *http.Request, id int) {
	if err := s.DeleteFishingDayUC.DeleteFishingDay(id); err != nil {
		apierr.Write(w, err)
		return
	}
	writeEmpty(w, http.StatusOK)
}

func (s *Server) FishingDayListGet(w http.ResponseWriter, _ *http.Request, params api.FishingDayListGetParams) {
	page, size, sortDirection, sortBy := 0, 10, "asc", "id"
	var zona string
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
	if params.Zona != nil {
		zona = *params.Zona
	}
	res, err := s.SearchFishingDaysByFilterUC.FindByFilters(zona, model.PageRequest{Page: page, Size: size, SortDirection: sortDirection, SortBy: sortBy})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.PageFishingDays(res))
}

func (s *Server) GetFishingDaysByYear(w http.ResponseWriter, _ *http.Request, year int) {
	if year < 2024 {
		apierr.BadRequest(w, "")
		return
	}
	items, err := s.SearchFishingDaysByYearUC.FindByYear(year)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.FishingDayList(items))
}

func (s *Server) CreateFishingDayCatch(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InCreateFishingDayCatchRequest](r,
		"fishId", "notes", "latitude", "longitude", "latitudeImg",
		"longitudeImg", "idFishingDay", "sightingTime", "idBait")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	id, err := s.CreateFishingDayCatchUC.CreateFishingDayCatch(model.InCreateFishingDayCatchModel{
		Caught:       req.Caught,
		FishID:       &req.FishId,
		IDBait:       &req.IdBait,
		IDFishingDay: &req.IdFishingDay,
		Latitude:     &req.Latitude,
		LatitudeImg:  &req.LatitudeImg,
		Longitude:    &req.Longitude,
		LongitudeImg: &req.LongitudeImg,
		Notes:        &req.Notes,
		SightingTime: &req.SightingTime,
		Weight:       req.Weight,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, id)
}

func (s *Server) EditFishingDayCatch(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InEditFishingDayCatchRequest](r,
		"idFishingDayCatch", "fishId", "notes", "latitude", "longitude",
		"latitudeImg", "longitudeImg", "sightingTime", "idBait")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	_, err = s.EditFishingDayCatchUC.EditFishingDayCatch(model.InEditFishingDayCatchModel{
		Caught:            req.Caught,
		FishID:            &req.FishId,
		IDBait:            &req.IdBait,
		IDFishingDayCatch: &req.IdFishingDayCatch,
		Latitude:          &req.Latitude,
		LatitudeImg:       &req.LatitudeImg,
		Longitude:         &req.Longitude,
		LongitudeImg:      &req.LongitudeImg,
		Notes:             &req.Notes,
		SightingTime:      &req.SightingTime,
		Weight:            req.Weight,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, req.IdFishingDayCatch)
}

func (s *Server) DeleteFishingDayCatch(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InDeleteFishingDayCatchRequest](r, "fishingDayCatchId")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	if err := s.DeleteFishingDayCatchUC.DeleteFishingDayCatchByID(req.FishingDayCatchId); err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, req.FishingDayCatchId)
}

func (s *Server) GetFishingDayCatchById(w http.ResponseWriter, _ *http.Request, id int) {
	res, err := s.GetFishingDayCatchUC.FindByID(id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.FishingDayCatch(res))
}
