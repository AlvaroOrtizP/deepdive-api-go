package usecase

import (
	"errors"
	"mime/multipart"
	"testing"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func TestGetBaits(t *testing.T) {
	baits := []model.BaitModel{{ID: intPtr(1), Name: stringPtr("Gusano")}}
	u := NewGetBaits(&fakeBait{all: baits})
	got, err := u.GetAllBaits()
	assertNoError(t, err)
	assertEqual(t, got, baits)

	u = NewGetBaits(&fakeBait{allErr: errBoom})
	if _, err := u.GetAllBaits(); !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestCreateConfiguration(t *testing.T) {
	input := model.ConfigurationModel{Active: true, IDWindguru: intPtr(11)}
	u := NewCreateConfiguration(&fakeConfiguration{})
	got, err := u.CreateConfiguration(input)
	assertNoError(t, err)
	assertEqual(t, got, input)

	u = NewCreateConfiguration(&fakeConfiguration{save: func(model.ConfigurationModel) (model.ConfigurationModel, error) {
		return model.ConfigurationModel{}, errBoom
	}})
	if _, err := u.CreateConfiguration(input); !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestUpdateConfiguration(t *testing.T) {
	input := model.ConfigurationModel{ID: intPtr(1), Active: true}
	u := NewUpdateConfiguration(&fakeConfiguration{})
	got, err := u.UpdateConfiguration(1, input)
	assertNoError(t, err)
	assertEqual(t, got, input)

	u = NewUpdateConfiguration(&fakeConfiguration{update: func(int, model.ConfigurationModel) (model.ConfigurationModel, error) {
		return model.ConfigurationModel{}, errBoom
	}})
	if _, err := u.UpdateConfiguration(1, input); !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestDeleteConfiguration(t *testing.T) {
	configuration := model.ConfigurationModel{ID: intPtr(1), IDWindguru: intPtr(11)}
	var checkedID int
	fake := &fakeConfiguration{
		getByID: func(int) (model.ConfigurationModel, error) { return configuration, nil },
		has: func(id int) (bool, error) {
			checkedID = id
			return false, nil
		},
	}
	assertNoError(t, NewDeleteConfiguration(fake).DeleteConfiguration(1))
	assertEqual(t, checkedID, 11)

	fake = &fakeConfiguration{
		getByID: func(int) (model.ConfigurationModel, error) { return configuration, nil },
		has:     func(int) (bool, error) { return true, nil },
	}
	err := NewDeleteConfiguration(fake).DeleteConfiguration(1)
	var inUse *errs.ErrInUse
	if !errors.As(err, &inUse) {
		t.Fatalf("quiere ErrInUse, obtenido %v", err)
	}
	assertEqual(t, inUse.Error(), "No se puede eliminar la configuracion con id 1 porque tiene registros de inmersion o pesca asociados.")

	fake = &fakeConfiguration{getByID: func(int) (model.ConfigurationModel, error) {
		return model.ConfigurationModel{}, errBoom
	}}
	if err := NewDeleteConfiguration(fake).DeleteConfiguration(1); !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetConfigurationList(t *testing.T) {
	want := []model.ConfigurationModel{{ID: intPtr(1)}}
	got, err := NewGetConfigurationList(&fakeConfiguration{
		getAll: func() ([]model.ConfigurationModel, error) { return want, nil },
	}).GetConfigurationList()
	assertNoError(t, err)
	assertEqual(t, got, want)
}

func TestGetConfigurationPaginated(t *testing.T) {
	page := model.PageRequest{Page: 2, Size: 5}
	want := model.Page[model.ConfigurationModel]{Content: []model.ConfigurationModel{{ID: intPtr(1)}}, Number: 2, Size: 5}
	got, err := NewGetConfigurationPaginated(&fakeConfiguration{
		findAll: func(gotPage model.PageRequest) (model.Page[model.ConfigurationModel], error) {
			assertEqual(t, gotPage, page)
			return want, nil
		},
	}).GetConfigurationPaginated(page)
	assertNoError(t, err)
	assertEqual(t, got, want)
}

func TestCreateGeographicalLocation(t *testing.T) {
	input := model.GeographicalLocationModel{Name: "Santander", Site: "Películos"}
	var saved model.GeographicalLocationModel
	id, err := NewCreateGeographicalLocation(&fakeLocation{save: func(location model.GeographicalLocationModel) (model.GeographicalLocationModel, error) {
		saved = location
		location.ID = intPtr(8)
		return location, nil
	}}).CreateGeographicalLocation(input)
	assertNoError(t, err)
	assertEqual(t, id, 8)
	assertEqual(t, *saved.Zoom, defaultZoom)

	id, err = NewCreateGeographicalLocation(&fakeLocation{save: func(model.GeographicalLocationModel) (model.GeographicalLocationModel, error) {
		return model.GeographicalLocationModel{}, errBoom
	}}).CreateGeographicalLocation(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
	assertEqual(t, id, 0)
}

func TestEditGeographicalLocation(t *testing.T) {
	input := model.GeographicalLocationModel{ID: intPtr(8), Name: "Santander"}
	var saved model.GeographicalLocationModel
	id, err := NewEditGeographicalLocation(&fakeLocation{
		findByID: func(id int) (model.GeographicalLocationModel, error) {
			assertEqual(t, id, 8)
			return input, nil
		},
		save: func(location model.GeographicalLocationModel) (model.GeographicalLocationModel, error) {
			saved = location
			return location, nil
		},
	}).EditGeographicalLocation(input)
	assertNoError(t, err)
	assertEqual(t, id, 8)
	assertEqual(t, *saved.Zoom, defaultZoom)

	_, err = NewEditGeographicalLocation(&fakeLocation{findByID: func(int) (model.GeographicalLocationModel, error) {
		return model.GeographicalLocationModel{}, errBoom
	}}).EditGeographicalLocation(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestDeleteGeographicalLocation(t *testing.T) {
	assertNoError(t, NewDeleteGeographicalLocation(&fakeLocation{}).DeleteGeographicalLocation(8))

	err := NewDeleteGeographicalLocation(&fakeLocation{delete: func(int) error { return errBoom }}).DeleteGeographicalLocation(8)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchAllGeographical(t *testing.T) {
	want := []model.GeographicalLocationModel{sampleLocation()}
	got, err := NewSearchAllGeographical(&fakeLocation{
		findAll: func() ([]model.GeographicalLocationModel, error) { return want, nil },
	}).FindAll()
	assertNoError(t, err)
	assertEqual(t, got, want)
}

func TestSearchGeographicalByFilters(t *testing.T) {
	want := sampleLocation()
	got, err := NewSearchGeographicalByFilters(&fakeLocation{
		findNameSite: func(name, site string) (*model.GeographicalLocationModel, error) {
			assertEqual(t, name, "Santander")
			assertEqual(t, site, "Películos")
			return &want, nil
		},
	}).FindByNameAndSite("Santander", "Películos")
	assertNoError(t, err)
	assertEqual(t, *got, want)

	_, err = NewSearchGeographicalByFilters(&fakeLocation{findNameSite: func(string, string) (*model.GeographicalLocationModel, error) {
		return nil, nil
	}}).FindByNameAndSite("x", "y")
	assertErrorIs(t, err, errs.ErrNotFound)
}

func TestSearchGeographicalByID(t *testing.T) {
	want := sampleLocation()
	got, err := NewSearchGeographicalByID(&fakeLocation{findByID: func(int) (model.GeographicalLocationModel, error) {
		return want, nil
	}}).FindByID(7)
	assertNoError(t, err)
	assertEqual(t, *got, want)

	_, err = NewSearchGeographicalByID(&fakeLocation{findByID: func(int) (model.GeographicalLocationModel, error) {
		return model.GeographicalLocationModel{}, errBoom
	}}).FindByID(7)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetTideTableByID(t *testing.T) {
	want := sampleTide()
	key := model.TideTableIDModel{Day: 15, Month: 6, Year: 2026, IDWindguru: 11}
	got, err := NewGetTideTableByID(&fakeTide{find: func(id model.TideTableIDModel) (model.TideTableModel, error) {
		assertEqual(t, id, key)
		return want, nil
	}}).FindByID(key)
	assertNoError(t, err)
	assertEqual(t, got, want)
}

func TestUploadImage(t *testing.T) {
	got, err := NewUploadImage(&fakeStorage{upload: func(_ *multipart.FileHeader, imageType, name string) (string, error) {
		assertEqual(t, imageType, "fish")
		assertEqual(t, name, "pez")
		return "url", nil
	}}).UploadImage(nil, "fish", "pez")
	assertNoError(t, err)
	assertEqual(t, got, "url")

	_, err = NewUploadImage(&fakeStorage{upload: func(*multipart.FileHeader, string, string) (string, error) {
		return "", errBoom
	}}).UploadImage(nil, "fish", "pez")
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func sampleWeekRequest() model.GetDataWeekRequestModel {
	return model.GetDataWeekRequestModel{
		Page: intPtr(0), Size: intPtr(14), IDWindguru: intPtr(11),
		FromYear: intPtr(2026), FromMonth: intPtr(6), FromDay: intPtr(15),
		ToYear: intPtr(2026), ToMonth: intPtr(6), ToDay: intPtr(15),
	}
}

func TestGetDeepDiveByDays(t *testing.T) {
	want := model.Page[model.WindConditionsModel]{
		Content: []model.WindConditionsModel{{Wind: intPtr(12)}}, Number: 0, Size: 14,
	}
	got, err := NewGetDeepDiveByDays(&fakeWind{get: func(input model.GetDataWeekRequestModel, onlyImpares bool) (model.Page[model.WindConditionsModel], error) {
		assertEqual(t, input, sampleWeekRequest())
		assertEqual(t, onlyImpares, false)
		return want, nil
	}}).GetDeepDiveDataByDays(sampleWeekRequest())
	assertNoError(t, err)
	assertEqual(t, got, want)

	_, err = NewGetDeepDiveByDays(&fakeWind{}).GetDeepDiveDataByDays(model.GetDataWeekRequestModel{})
	assertErrorIs(t, err, errs.ErrInvalidWindData)

	_, err = NewGetDeepDiveByDays(&fakeWind{get: func(model.GetDataWeekRequestModel, bool) (model.Page[model.WindConditionsModel], error) {
		return model.Page[model.WindConditionsModel]{}, errBoom
	}}).GetDeepDiveDataByDays(sampleWeekRequest())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}
