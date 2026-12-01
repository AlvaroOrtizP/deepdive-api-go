package usecase

import (
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/domain/validator"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// FishSightingService agrupa los tres métodos públicos de
// RegisterFishSightingUseCase sin crear dependencias circulares.
type FishSightingService interface {
	RegisterSighting(input model.RegisterFishSightingInput) error
	RecalculateFishSightings(fishID int) error
	DeleteSightingByFishIDAndDate(fishID int, sightingDate string) error
}

func invalidInteger(value *int) bool {
	return value == nil || *value < 1
}

func invalidString(value *string) bool {
	return value == nil || strings.TrimSpace(*value) == ""
}

func invalidFloat(value *float64) bool {
	return value == nil
}

func getOrDefault[T any](newValue *T, current T) T {
	if newValue != nil {
		return *newValue
	}
	return current
}

func notFound(message string) error {
	return fmt.Errorf("%w: %s", errs.ErrNotFound, message)
}

func invalidWindData() error {
	return errs.ErrInvalidWindData
}

func invalidFishing(message string) error {
	return fmt.Errorf("%w: %s", errs.ErrInvalidFishing, message)
}

// internalError replica las excepciones de Java que no tienen traducción
// específica: el adaptador HTTP las convierte en 500.
func internalError(message string) error {
	return errors.New(message)
}

// findLocationAndTide reproduce el orden común de create/update de día:
// ubicación por id y marea por (día, mes, año, idWindguru de la ubicación).
func findLocationAndTide(
	locations driving.SearchGeographicalByIdPort,
	tideTables driven.TideTable,
	idGeographicLocation, day, month, year int,
) (*model.GeographicalLocationModel, model.TideTableModel, error) {
	location, err := locations.FindByID(idGeographicLocation)
	if err != nil {
		return nil, model.TideTableModel{}, err
	}
	if location == nil {
		return nil, model.TideTableModel{}, notFound("GeographicalLocation location not found")
	}

	tideTable, err := tideTables.FindByID(model.TideTableIDModel{
		Day:        day,
		Month:      month,
		Year:       year,
		IDWindguru: idValue(location.IDWindguru),
	})
	if err != nil {
		return nil, model.TideTableModel{}, err
	}
	return location, tideTable, nil
}

func intPtr(value int) *int { return &value }

func stringPtr(value string) *string { return &value }

func floatPtr(value float64) *float64 { return &value }

func boolPtr(value bool) *bool { return &value }

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func floatValue(value *float64) float64 {
	if value == nil {
		return 0
	}
	return *value
}

// sightingDate formatea la fecha del día como dd/MM, igual que Java.
func sightingDate(day, month int) string {
	return fmt.Sprintf("%02d/%02d", day, month)
}

// sortSightingDates ordena por mes y luego por día, sin tener en cuenta el año.
func sortSightingDates(dates []string) {
	sort.SliceStable(dates, func(i, j int) bool {
		mi, di := monthDay(dates[i])
		mj, dj := monthDay(dates[j])
		if mi != mj {
			return mi < mj
		}
		return di < dj
	})
}

func monthDay(date string) (int, int) {
	parts := strings.Split(date, "/")
	if len(parts) < 2 {
		return 0, 0
	}
	day, _ := strconv.Atoi(parts[0])
	month, _ := strconv.Atoi(parts[1])
	return month, day
}

func validateTimeOrError(value string) error {
	return validator.ValidateTime(value)
}

// emptyPage porta Collections.emptyList()/PageImpl vacío de Java.
func emptyPage[T any](page model.PageRequest) model.Page[T] {
	return model.Page[T]{Number: page.Page, Size: page.Size}
}
