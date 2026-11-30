package model

import "strings"

// NA es el valor que Java guarda en los campos de fecha opcionales ausentes.
const NA = "NA"

// FishFieldNormalizer porta FishFieldNormalizer: convierte a NA los campos de
// fecha opcionales que no tienen valor y permite detectar fechas reales.
type FishFieldNormalizer struct{}

// NormalizeDates normaliza los cinco campos de fecha de una especie.
func (FishFieldNormalizer) NormalizeDates(dates *FishDates) {
	if dates == nil {
		return
	}
	dates.FirstSighting = normalizeDate(dates.FirstSighting)
	dates.FirstLast = normalizeDate(dates.FirstLast)
	dates.StartSeason = normalizeDate(dates.StartSeason)
	dates.EndSeason = normalizeDate(dates.EndSeason)
	dates.FirstLifeWarning = normalizeDate(dates.FirstLifeWarning)
}

// NormalizeFish normaliza un FishModel completo.
func (n FishFieldNormalizer) NormalizeFish(fish *FishModel) {
	if fish == nil {
		return
	}
	n.NormalizeDates(&fish.FishDates)
}

// NormalizeCreateFish normaliza una entrada de creación.
func (n FishFieldNormalizer) NormalizeCreateFish(fish *InCreateFishModel) {
	if fish == nil {
		return
	}
	n.NormalizeDates(&fish.FishDates)
}

// NormalizeEditFish normaliza una entrada de edición.
func (n FishFieldNormalizer) NormalizeEditFish(fish *InEditFishModel) {
	if fish == nil {
		return
	}
	n.NormalizeDates(&fish.FishDates)
}

// HasRealDate indica si una fecha contiene un valor distinto de NA y vacío.
func HasRealDate(value *string) bool {
	if value == nil {
		return false
	}
	trimmed := strings.TrimSpace(*value)
	return trimmed != "" && !strings.EqualFold(trimmed, NA)
}

// HasRealSightingDates indica si hay alguna fecha de avistamiento real.
func HasRealSightingDates(dates FishDates) bool {
	return HasRealDate(dates.FirstSighting) || HasRealDate(dates.FirstLast)
}

func normalizeDate(value *string) *string {
	if value == nil || strings.TrimSpace(*value) == "" {
		result := NA
		return &result
	}
	return value
}
