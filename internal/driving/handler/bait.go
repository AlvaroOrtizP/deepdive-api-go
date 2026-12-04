package handler

import (
	"net/http"

	"deepdive-api/internal/driving/apierr"
	"deepdive-api/internal/driving/mapper"
)

func (s *Server) GetBaits(w http.ResponseWriter, _ *http.Request) {
	items, err := s.BaitsUC.GetAllBaits()
	if err != nil {
		apierr.Write(w, err)
		return
	}
	writeJSON(w, http.StatusOK, mapper.Baits(items))
}
