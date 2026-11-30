// Package usecase contiene los casos de uso del dominio.
// Esta primera versión solo garantiza la aserción de compilación del puerto; la
// lógica se porta en la Fase 5.
package usecase

import (
	"errors"

	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driving"
)

// CreateDiveDay es el esqueleto del caso de uso de creación de dive day.
type CreateDiveDay struct{}

var _ driving.CreateDiveDayPort = (*CreateDiveDay)(nil)

// CreateDiveDay implementa driving.CreateDiveDayPort.
func (*CreateDiveDay) CreateDiveDay(model.InCreateDailyDivingModel) (int, error) {
	return 0, errors.New("not implemented")
}
