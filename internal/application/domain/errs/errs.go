// Package errs define los errores de dominio de la capa de aplicación.
// Los adaptadores (HTTP, persistencia) los traducen a su semántica.
package errs

import (
	"errors"
	"fmt"
)

// Recursos usados por ErrInUse.
const (
	ResourceDiveDay       = "dive day"
	ResourceFishingDay    = "fishing day"
	ResourceConfiguration = "configuration"
)

// Errores centinela del dominio. Los adaptadores usan errors.Is/errors.As para
// decidir el código HTTP y si el cuerpo debe ir vacío o con message.
var (
	ErrNotFound        = errors.New("Recurso no encontrado")
	ErrInvalidWindData = errors.New("Los datos para obtener las condiciones climaticas no son válidos.")
	ErrInvalidFishing  = errors.New("Los datos para crear el Fishing no son válidos.")
	ErrInvalidTime     = errors.New("Formato de hora no válido")
	ErrDuplicateFish   = errors.New("Ya existe un pez con el nombre indicado en el sitio indicado")
	ErrIntegrity       = errors.New("Conflicto de integridad con los datos existentes.")
	ErrDuplicateKey    = errors.New("Ya existe un pez con el mismo nombre y sitio.")
	ErrTooLarge        = errors.New("La imagen supera el tamano maximo permitido (10 MB).")
	ErrInvalidData     = errors.New("Los parametros de busqueda no son válidos.")
)

// ErrInUse representa un borrado bloqueado por registros asociados.
type ErrInUse struct {
	Resource string
	ID       int
}

func (e *ErrInUse) Error() string {
	switch e.Resource {
	case ResourceDiveDay:
		return fmt.Sprintf("No se puede eliminar el dia de buceo con id %d porque tiene pescas asociadas.", e.ID)
	case ResourceFishingDay:
		return fmt.Sprintf("No se puede eliminar el dia de pesca con id %d porque tiene capturas asociadas.", e.ID)
	case ResourceConfiguration:
		return fmt.Sprintf("No se puede eliminar la configuracion con id %d porque tiene registros de inmersion o pesca asociados.", e.ID)
	default:
		return fmt.Sprintf("No se puede eliminar %s con id %d porque tiene registros asociados.", e.Resource, e.ID)
	}
}

// NewInUse construye un error de recurso en uso.
func NewInUse(resource string, id int) error {
	return &ErrInUse{Resource: resource, ID: id}
}

// DuplicateFishError añade nombre y sitio al mensaje de DuplicateFishNameException.
type DuplicateFishError struct {
	Name string
	Site string
}

func (e *DuplicateFishError) Error() string {
	return fmt.Sprintf("Ya existe un pez con el nombre '%s' en el sitio '%s'", e.Name, e.Site)
}

// Unwrap permite clasificar el error con errors.Is(err, ErrDuplicateFish).
func (e *DuplicateFishError) Unwrap() error {
	return ErrDuplicateFish
}

// NewDuplicateFish construye el error de pez duplicado con los valores del registro.
func NewDuplicateFish(name, site string) error {
	return &DuplicateFishError{Name: name, Site: site}
}
