package errs

import (
	"errors"
	"testing"
)

func TestDuplicateFishError(t *testing.T) {
	err := NewDuplicateFish("Lubina", "RIA")

	if !errors.Is(err, ErrDuplicateFish) {
		t.Fatal("NewDuplicateFish debe clasificarse como ErrDuplicateFish")
	}

	want := "Ya existe un pez con el nombre 'Lubina' en el sitio 'RIA'"
	if err.Error() != want {
		t.Fatalf("Error() = %q, quiere %q", err.Error(), want)
	}
}

func TestErrInUseMessages(t *testing.T) {
	cases := []struct {
		name     string
		resource string
		id       int
		want     string
	}{
		{
			name:     "dive day",
			resource: ResourceDiveDay,
			id:       12,
			want:     "No se puede eliminar el dia de buceo con id 12 porque tiene pescas asociadas.",
		},
		{
			name:     "fishing day",
			resource: ResourceFishingDay,
			id:       34,
			want:     "No se puede eliminar el dia de pesca con id 34 porque tiene capturas asociadas.",
		},
		{
			name:     "configuration",
			resource: ResourceConfiguration,
			id:       56,
			want:     "No se puede eliminar la configuracion con id 56 porque tiene registros de inmersion o pesca asociados.",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := NewInUse(tc.resource, tc.id)
			var inUse *ErrInUse
			if !errors.As(err, &inUse) {
				t.Fatal("NewInUse debe devolver *ErrInUse")
			}
			if inUse.Resource != tc.resource || inUse.ID != tc.id {
				t.Fatalf("ErrInUse = %+v, quiere resource=%q id=%d", inUse, tc.resource, tc.id)
			}
			if err.Error() != tc.want {
				t.Fatalf("Error() = %q, quiere %q", err.Error(), tc.want)
			}
		})
	}
}

func TestSentinelMessages(t *testing.T) {
	cases := []struct {
		err  error
		want string
	}{
		{ErrIntegrity, "Conflicto de integridad con los datos existentes."},
		{ErrDuplicateKey, "Ya existe un pez con el mismo nombre y sitio."},
		{ErrTooLarge, "La imagen supera el tamano maximo permitido (10 MB)."},
	}

	for _, tc := range cases {
		if tc.err.Error() != tc.want {
			t.Errorf("Error() = %q, quiere %q", tc.err.Error(), tc.want)
		}
	}
}
