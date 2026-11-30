// Package postgres contiene los adaptadores de persistencia.
// Este adaptador es un esqueleto para la aserción de compilación del puerto;
// las consultas SQL se portan en fases posteriores.
package postgres

import (
	"errors"

	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
)

// DiveDayAdapter implementa driven.DiveDay sin consultas todavía.
type DiveDayAdapter struct{}

var _ driven.DiveDay = (*DiveDayAdapter)(nil)

func notImplemented() error {
	return errors.New("not implemented")
}

// FindByID implementa driven.DiveDay.
func (*DiveDayAdapter) FindByID(int) (model.DiveDayModel, error) {
	return model.DiveDayModel{}, notImplemented()
}

// Save implementa driven.DiveDay.
func (*DiveDayAdapter) Save(model.InCreateDailyDivingModel, model.TideTableModel) (int, error) {
	return 0, notImplemented()
}

// Update implementa driven.DiveDay.
func (*DiveDayAdapter) Update(model.InUpdateDailyDivingModel, model.TideTableModel) (int, error) {
	return 0, notImplemented()
}

// FindByFilters implementa driven.DiveDay.
func (*DiveDayAdapter) FindByFilters(string, model.PageRequest) (model.Page[model.DiveDayDetailsModel], error) {
	return model.Page[model.DiveDayDetailsModel]{}, notImplemented()
}

// FindByYear implementa driven.DiveDay.
func (*DiveDayAdapter) FindByYear(int) ([]model.DiveDayDetailsModel, error) {
	return nil, notImplemented()
}

// HasFishingRecords implementa driven.DiveDay.
func (*DiveDayAdapter) HasFishingRecords(int) (bool, error) {
	return false, notImplemented()
}

// DeleteByID implementa driven.DiveDay.
func (*DiveDayAdapter) DeleteByID(int) error {
	return notImplemented()
}
