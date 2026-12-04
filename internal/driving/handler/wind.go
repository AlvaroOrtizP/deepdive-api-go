package handler

import (
	"net/http"

	"deepdive-api/internal/api"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) PostWindwuDataWeek(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[api.InGetDataWeekRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	page, err := s.GetWindByDaysUC.GetDeepDiveDataByDays(model.GetDataWeekRequestModel{
		FromDay: req.FromDay, FromMonth: req.FromMonth, FromYear: req.FromYear,
		IDWindguru: req.IdWindguru, Page: req.Page, Size: req.Size,
		ToDay: req.ToDay, ToMonth: req.ToMonth, ToYear: req.ToYear,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.OutGetDataWeek(page))
}

func (s *Server) PostWindwuDataWeekSummary(w http.ResponseWriter, r *http.Request) {
	req, err := decodeJSON[api.InGetDataWeekRequest](r)
	if err != nil {
		apierr.BadRequest(w, "")
		return
	}
	page, err := s.GetWindByDaysUC.GetDeepDiveDataByDays(model.GetDataWeekRequestModel{
		FromDay: req.FromDay, FromMonth: req.FromMonth, FromYear: req.FromYear,
		IDWindguru: req.IdWindguru, Page: req.Page, Size: req.Size,
		ToDay: req.ToDay, ToMonth: req.ToMonth, ToYear: req.ToYear,
	})
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.OutGetDataWeekSummary(page))
}
