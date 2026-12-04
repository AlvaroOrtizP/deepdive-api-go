package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) CreateDiveDay(w http.ResponseWriter, r *http.Request) {
	req, err := decodeRequired[api.InCreateDailyDivingRequest](r,
		"day", "month", "year", "beginning", "end", "assessment",
		"idGeographicLocation", "jellyfish", "visibility", "seaBackground",
		"fishGrass", "presencePlastic")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	id, err := s.CreateDiveDayUC.CreateDiveDay(model.InCreateDailyDivingModel{
		Assessment:           int(req.Assessment),
		Beginning:            req.Beginning,
		Day:                  req.Day,
		End:                  req.End,
		FishGrass:            int(req.FishGrass),
		IDGeographicLocation: req.IdGeographicLocation,
		Jellyfish:            int(req.Jellyfish),
		Month:                req.Month,
		Notes:                req.Notes,
		PresencePlastic:      int(req.PresencePlastic),
		SeaBackground:        int(req.SeaBackground),
		Visibility:           int(req.Visibility),
		Year:                 req.Year,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, id)
}

func (s *Server) GetDiveDay(w http.ResponseWriter, _ *http.Request, id int) {
	res, err := s.SearchDiveDayByIDUC.FindByID(id)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.DiveDayDetails(res))
}

func (s *Server) UpdateDiveDay(w http.ResponseWriter, r *http.Request, id int) {
	req, err := decodeRequired[api.InUpdateDailyDivingRequest](r,
		"day", "month", "year", "beginning", "end", "assessment",
		"idGeographicLocation", "jellyfish", "visibility", "seaBackground",
		"fishGrass", "presencePlastic")
	if err != nil {
		apierr.BadRequest(w, err.Error())
		return
	}
	_, err = s.UpdateDiveDayUC.UpdateDiveDay(model.InUpdateDailyDivingModel{
		ID:                   &id,
		Assessment:           int(req.Assessment),
		Beginning:            req.Beginning,
		Day:                  req.Day,
		End:                  req.End,
		FishGrass:            int(req.FishGrass),
		IDGeographicLocation: req.IdGeographicLocation,
		IDWindguru:           req.IdWindguru,
		Jellyfish:            int(req.Jellyfish),
		Month:                req.Month,
		Notes:                req.Notes,
		PresencePlastic:      int(req.PresencePlastic),
		SeaBackground:        int(req.SeaBackground),
		Visibility:           int(req.Visibility),
		Year:                 req.Year,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeEmpty(w, http.StatusOK)
}

func (s *Server) DeleteDiveDay(w http.ResponseWriter, _ *http.Request, id int) {
	if err := s.DeleteDiveDayUC.DeleteDiveDay(id); err != nil {
		apierr.Write(w, err)
		return
	}
	writeEmpty(w, http.StatusOK)
}

func (s *Server) GetDiveDaysByYear(w http.ResponseWriter, _ *http.Request, year int) {
	if year < 2024 {
		apierr.BadRequest(w, "")
		return
	}
	items, err := s.SearchDiveDaysByYearUC.FindByYear(year)
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.DiveDayList(items))
}

func (s *Server) DailyDivingListGet(w http.ResponseWriter, _ *http.Request, params api.DailyDivingListGetParams) {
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
	res, err := s.SearchDiveDaysByFiltersUC.FindByFilters(zona, model.PageRequest{Page: page, Size: size, SortDirection: sortDirection, SortBy: sortBy})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.PageDiveDays(res))
}
