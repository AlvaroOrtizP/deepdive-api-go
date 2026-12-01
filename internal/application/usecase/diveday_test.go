package usecase

import (
	"errors"
	"testing"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func TestCreateDiveDay(t *testing.T) {
	location := sampleLocation()
	tide := sampleTide()
	input := sampleDiveDay()
	input.IDWindguru = nil

	var saved model.InCreateDailyDivingModel
	id, err := NewCreateDiveDay(
		&fakeGeoByID{find: func(id int) (*model.GeographicalLocationModel, error) {
			assertEqual(t, id, 7)
			return &location, nil
		}},
		&fakeDiveDay{save: func(in model.InCreateDailyDivingModel, gotTide model.TideTableModel) (int, error) {
			saved = in
			assertEqual(t, gotTide, tide)
			return 3, nil
		}},
		&fakeTide{find: func(key model.TideTableIDModel) (model.TideTableModel, error) {
			assertEqual(t, key, model.TideTableIDModel{Day: 15, Month: 6, Year: 2026, IDWindguru: 11})
			return tide, nil
		}},
	).CreateDiveDay(input)
	assertNoError(t, err)
	assertEqual(t, id, 3)
	assertEqual(t, saved.ID, (*int)(nil))
	assertEqual(t, *saved.IDWindguru, 11)
	assertEqual(t, *saved.GeographicalLocation, location)

	_, err = NewCreateDiveDay(&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) {
		return nil, errBoom
	}}, &fakeDiveDay{}, &fakeTide{}).CreateDiveDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateDiveDay(&fakeGeoByID{}, &fakeDiveDay{}, &fakeTide{}).CreateDiveDay(input)
	assertErrorIs(t, err, errs.ErrNotFound)

	_, err = NewCreateDiveDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeDiveDay{},
		&fakeTide{find: func(model.TideTableIDModel) (model.TideTableModel, error) {
			return model.TideTableModel{}, errBoom
		}},
	).CreateDiveDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateDiveDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeDiveDay{save: func(model.InCreateDailyDivingModel, model.TideTableModel) (int, error) {
			return 0, errBoom
		}},
		&fakeTide{},
	).CreateDiveDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestUpdateDiveDay(t *testing.T) {
	location := sampleLocation()
	input := sampleDiveDay()
	input.IDWindguru = nil

	var saved model.InUpdateDailyDivingModel
	id, err := NewUpdateDiveDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeDiveDay{update: func(in model.InUpdateDailyDivingModel, _ model.TideTableModel) (int, error) {
			saved = in
			return 3, nil
		}},
		&fakeTide{},
	).UpdateDiveDay(input)
	assertNoError(t, err)
	assertEqual(t, id, 3)
	assertEqual(t, *saved.ID, 3)
	assertEqual(t, *saved.IDWindguru, 11)

	_, err = NewUpdateDiveDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeDiveDay{},
		&fakeTide{find: func(model.TideTableIDModel) (model.TideTableModel, error) {
			return model.TideTableModel{}, errBoom
		}},
	).UpdateDiveDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestDeleteDiveDay(t *testing.T) {
	var deleted int
	fake := &fakeDiveDay{
		findByID:   func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil },
		hasFishing: func(int) (bool, error) { return false, nil },
		delete:     func(id int) error { deleted = id; return nil },
	}
	assertNoError(t, NewDeleteDiveDay(fake).DeleteDiveDay(3))
	assertEqual(t, deleted, 3)

	err := NewDeleteDiveDay(&fakeDiveDay{findByID: func(int) (model.DiveDayModel, error) {
		return model.DiveDayModel{}, errBoom
	}}).DeleteDiveDay(3)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteDiveDay(&fakeDiveDay{
		findByID:   func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil },
		hasFishing: func(int) (bool, error) { return true, nil },
	}).DeleteDiveDay(3)
	var inUse *errs.ErrInUse
	if !errors.As(err, &inUse) {
		t.Fatalf("quiere ErrInUse, obtenido %v", err)
	}
	assertEqual(t, inUse.Error(), "No se puede eliminar el dia de buceo con id 3 porque tiene pescas asociadas.")

	err = NewDeleteDiveDay(&fakeDiveDay{
		findByID:   func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil },
		hasFishing: func(int) (bool, error) { return false, errBoom },
	}).DeleteDiveDay(3)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchDiveDayByID(t *testing.T) {
	wantWind := []model.WindConditionsModel{{Wind: intPtr(12)}}
	got, err := NewSearchDiveDayByID(
		&fakeDiveDay{findByID: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeWindByDays{get: func(input model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error) {
			want := sampleWeekRequest()
			want.IDWindguru = intPtr(11)
			assertEqual(t, input, want)
			return model.Page[model.WindConditionsModel]{Content: wantWind}, nil
		}},
	).FindByID(3)
	assertNoError(t, err)
	assertEqual(t, got.WindConditions, wantWind)
	assertEqual(t, *got.ID, 3)

	_, err = NewSearchDiveDayByID(
		&fakeDiveDay{findByID: func(int) (model.DiveDayModel, error) { return model.DiveDayModel{}, errBoom }},
		&fakeWindByDays{},
	).FindByID(3)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	badDay := sampleDiveDay()
	badDay.IDWindguru = nil
	_, err = NewSearchDiveDayByID(
		&fakeDiveDay{findByID: func(int) (model.DiveDayModel, error) { return badDay, nil }},
		&fakeWindByDays{},
	).FindByID(3)
	assertErrorIs(t, err, errs.ErrInvalidWindData)

	_, err = NewSearchDiveDayByID(
		&fakeDiveDay{findByID: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeWindByDays{get: func(model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error) {
			return model.Page[model.WindConditionsModel]{}, errBoom
		}},
	).FindByID(3)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchDiveDaysByFilters(t *testing.T) {
	page := model.PageRequest{Page: 1, Size: 10}
	want := model.Page[model.DiveDayDetailsModel]{
		Content: []model.DiveDayDetailsModel{{ID: intPtr(3)}}, Number: 1, Size: 10,
	}
	got, err := NewSearchDiveDaysByFilters(&fakeDiveDay{findFilters: func(zona string, gotPage model.PageRequest) (model.Page[model.DiveDayDetailsModel], error) {
		assertEqual(t, zona, "Santander")
		assertEqual(t, gotPage, page)
		return want, nil
	}}).FindByFilters("Santander", page)
	assertNoError(t, err)
	assertEqual(t, got, want)

	got, err = NewSearchDiveDaysByFilters(&fakeDiveDay{}).FindByFilters("x", page)
	assertNoError(t, err)
	assertEqual(t, got, emptyPage[model.DiveDayDetailsModel](page))

	_, err = NewSearchDiveDaysByFilters(&fakeDiveDay{findFilters: func(string, model.PageRequest) (model.Page[model.DiveDayDetailsModel], error) {
		return model.Page[model.DiveDayDetailsModel]{}, errBoom
	}}).FindByFilters("x", page)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchDiveDaysByYear(t *testing.T) {
	want := []model.DiveDayDetailsModel{{ID: intPtr(3)}}
	got, err := NewSearchDiveDaysByYear(&fakeDiveDay{findYear: func(year int) ([]model.DiveDayDetailsModel, error) {
		assertEqual(t, year, 2026)
		return want, nil
	}}).FindByYear(2026)
	assertNoError(t, err)
	assertEqual(t, got, want)

	got, err = NewSearchDiveDaysByYear(&fakeDiveDay{}).FindByYear(2026)
	assertNoError(t, err)
	assertEqual(t, got, []model.DiveDayDetailsModel{})

	_, err = NewSearchDiveDaysByYear(&fakeDiveDay{findYear: func(int) ([]model.DiveDayDetailsModel, error) {
		return nil, errBoom
	}}).FindByYear(2026)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}
