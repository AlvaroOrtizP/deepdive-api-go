package usecase

import (
	"errors"
	"testing"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func validFishingDayInput() model.InCreateFishingDayModel {
	input := sampleFishingDay()
	input.Beginning = "09:00"
	input.End = "13:00"
	return input
}

func validCatchInput() model.InCreateFishingDayCatchModel {
	return model.InCreateFishingDayCatchModel{
		FishID:       intPtr(2),
		Caught:       boolPtr(true),
		Notes:        stringPtr("notas"),
		Weight:       floatPtr(1.5),
		Latitude:     floatPtr(43.5),
		Longitude:    floatPtr(-3.8),
		LatitudeImg:  floatPtr(10),
		LongitudeImg: floatPtr(20),
		IDFishingDay: intPtr(4),
		IDBait:       intPtr(1),
		SightingTime: stringPtr("10:30"),
	}
}

func validEditCatchInput() model.InEditFishingDayCatchModel {
	return model.InEditFishingDayCatchModel{
		IDFishingDayCatch: intPtr(9),
		FishID:            intPtr(2),
		Caught:            boolPtr(false),
		Notes:             stringPtr("notas"),
		Weight:            floatPtr(1.5),
		Latitude:          floatPtr(43.5),
		Longitude:         floatPtr(-3.8),
		LatitudeImg:       floatPtr(10),
		LongitudeImg:      floatPtr(20),
		IDBait:            intPtr(1),
		SightingTime:      stringPtr("10:30"),
	}
}

func TestCreateFishingDay(t *testing.T) {
	location := sampleLocation()
	input := validFishingDayInput()
	var saved model.InCreateFishingDayModel
	id, err := NewCreateFishingDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeFishingDay{save: func(in model.InCreateFishingDayModel, _ model.TideTableModel) (int, error) {
			saved = in
			return 4, nil
		}},
		&fakeTide{},
	).CreateFishingDay(input)
	assertNoError(t, err)
	assertEqual(t, id, 4)
	assertEqual(t, saved.ID, (*int)(nil))
	assertEqual(t, *saved.GeographicalLocation, location)

	geoCalls := 0
	bad := input
	bad.Beginning = "25:00"
	_, err = NewCreateFishingDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { geoCalls++; return &location, nil }},
		&fakeFishingDay{}, &fakeTide{},
	).CreateFishingDay(bad)
	assertErrorIs(t, err, errs.ErrInvalidTime)
	assertEqual(t, geoCalls, 0)

	bad = input
	bad.End = "10:60"
	_, err = NewCreateFishingDay(&fakeGeoByID{}, &fakeFishingDay{}, &fakeTide{}).CreateFishingDay(bad)
	assertErrorIs(t, err, errs.ErrInvalidTime)

	_, err = NewCreateFishingDay(&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) {
		return nil, errBoom
	}}, &fakeFishingDay{}, &fakeTide{}).CreateFishingDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFishingDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeFishingDay{},
		&fakeTide{find: func(model.TideTableIDModel) (model.TideTableModel, error) {
			return model.TideTableModel{}, errBoom
		}},
	).CreateFishingDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFishingDay(
		&fakeGeoByID{find: func(int) (*model.GeographicalLocationModel, error) { return &location, nil }},
		&fakeFishingDay{save: func(model.InCreateFishingDayModel, model.TideTableModel) (int, error) {
			return 0, errBoom
		}},
		&fakeTide{},
	).CreateFishingDay(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestCreateFishingDayCatch(t *testing.T) {
	var saved model.FishingDayCatchModel
	var registered model.RegisterFishSightingInput
	id, err := NewCreateFishingDayCatch(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeCatch{save: func(in model.FishingDayCatchModel) (int, error) {
			saved = in
			return 9, nil
		}},
		&fakeBait{exists: true},
		&fakeSightingService{register: func(in model.RegisterFishSightingInput) error {
			registered = in
			return nil
		}},
	).CreateFishingDayCatch(validCatchInput())
	assertNoError(t, err)
	assertEqual(t, id, 4)
	assertEqual(t, saved.ID, (*int)(nil))
	assertEqual(t, *saved.Name, "Santander")
	assertEqual(t, *saved.Site, "Películos")
	assertEqual(t, *saved.IDFishingDay, 4)
	assertEqual(t, saved.BaitName, (*string)(nil))
	assertEqual(t, *saved.GeographicalLocationID, 7)
	assertEqual(t, registered, model.RegisterFishSightingInput{FishID: 2, Date: "15/06"})

	invalid := []struct {
		name   string
		mutate func(*model.InCreateFishingDayCatchModel)
	}{
		{"fishId", func(in *model.InCreateFishingDayCatchModel) { in.FishID = nil }},
		{"notes", func(in *model.InCreateFishingDayCatchModel) { in.Notes = stringPtr(" ") }},
		{"weight", func(in *model.InCreateFishingDayCatchModel) { in.Weight = nil }},
		{"latitude", func(in *model.InCreateFishingDayCatchModel) { in.Latitude = nil }},
		{"longitude", func(in *model.InCreateFishingDayCatchModel) { in.Longitude = nil }},
		{"latitudeImg", func(in *model.InCreateFishingDayCatchModel) { in.LatitudeImg = nil }},
		{"longitudeImg", func(in *model.InCreateFishingDayCatchModel) { in.LongitudeImg = nil }},
		{"idFishingDay", func(in *model.InCreateFishingDayCatchModel) { in.IDFishingDay = intPtr(0) }},
		{"idBait", func(in *model.InCreateFishingDayCatchModel) { in.IDBait = nil }},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			input := validCatchInput()
			tc.mutate(&input)
			_, err := NewCreateFishingDayCatch(&fakeFishingDay{}, &fakeCatch{}, &fakeBait{}, &fakeSightingService{}).CreateFishingDayCatch(input)
			assertErrorIs(t, err, errs.ErrInvalidFishing)
		})
	}

	badTime := validCatchInput()
	badTime.SightingTime = stringPtr("10:70")
	_, err = NewCreateFishingDayCatch(&fakeFishingDay{}, &fakeCatch{}, &fakeBait{}, &fakeSightingService{}).CreateFishingDayCatch(badTime)
	assertErrorIs(t, err, errs.ErrInvalidTime)

	_, err = NewCreateFishingDayCatch(&fakeFishingDay{}, &fakeCatch{}, &fakeBait{}, &fakeSightingService{}).
		CreateFishingDayCatch(validCatchInput())
	assertErrorIs(t, err, errs.ErrNotFound)

	_, err = NewCreateFishingDayCatch(&fakeFishingDay{}, &fakeCatch{}, &fakeBait{existsErr: errBoom}, &fakeSightingService{}).
		CreateFishingDayCatch(validCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFishingDayCatch(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return model.FishingDayModel{}, errBoom }},
		&fakeCatch{}, &fakeBait{exists: true}, &fakeSightingService{},
	).CreateFishingDayCatch(validCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	noGeo := sampleFishingDay()
	noGeo.GeographicalLocation = nil
	_, err = NewCreateFishingDayCatch(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return noGeo, nil }},
		&fakeCatch{}, &fakeBait{exists: true}, &fakeSightingService{},
	).CreateFishingDayCatch(validCatchInput())
	if err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("quiere error interno, obtenido %v", err)
	}

	_, err = NewCreateFishingDayCatch(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeCatch{save: func(model.FishingDayCatchModel) (int, error) { return 0, errBoom }},
		&fakeBait{exists: true}, &fakeSightingService{},
	).CreateFishingDayCatch(validCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFishingDayCatch(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeCatch{}, &fakeBait{exists: true},
		&fakeSightingService{register: func(model.RegisterFishSightingInput) error { return errBoom }},
	).CreateFishingDayCatch(validCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestDeleteFishingDayCatch(t *testing.T) {
	var deleted int
	var removed model.RegisterFishSightingInput
	err := NewDeleteFishingDayCatch(
		&fakeCatch{
			find:   func(int) (model.FishingDayCatchModel, error) { return sampleCatch(), nil },
			delete: func(id int) error { deleted = id; return nil },
		},
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeSightingService{delete: func(fishID int, date string) error {
			removed = model.RegisterFishSightingInput{FishID: fishID, Date: date}
			return nil
		}},
	).DeleteFishingDayCatchByID(9)
	assertNoError(t, err)
	assertEqual(t, deleted, 9)
	assertEqual(t, removed, model.RegisterFishSightingInput{FishID: 2, Date: "15/06"})

	err = NewDeleteFishingDayCatch(&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) {
		return model.FishingDayCatchModel{}, errBoom
	}}, &fakeFishingDay{}, &fakeSightingService{}).DeleteFishingDayCatchByID(9)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteFishingDayCatch(&fakeCatch{}, &fakeFishingDay{}, &fakeSightingService{}).DeleteFishingDayCatchByID(9)
	assertErrorIs(t, err, errs.ErrNotFound)

	err = NewDeleteFishingDayCatch(
		&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) { return sampleCatch(), nil }},
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return model.FishingDayModel{}, errBoom }},
		&fakeSightingService{},
	).DeleteFishingDayCatchByID(9)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteFishingDayCatch(
		&fakeCatch{
			find:   func(int) (model.FishingDayCatchModel, error) { return sampleCatch(), nil },
			delete: func(int) error { return errBoom },
		},
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeSightingService{},
	).DeleteFishingDayCatchByID(9)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteFishingDayCatch(
		&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) { return sampleCatch(), nil }},
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeSightingService{delete: func(int, string) error { return errBoom }},
	).DeleteFishingDayCatchByID(9)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	noFish := sampleCatch()
	noFish.FishID = nil
	deleteCalls := 0
	err = NewDeleteFishingDayCatch(
		&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) { return noFish, nil }},
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeSightingService{delete: func(int, string) error { deleteCalls++; return nil }},
	).DeleteFishingDayCatchByID(9)
	assertNoError(t, err)
	assertEqual(t, deleteCalls, 0)
}

func TestDeleteFishingDay(t *testing.T) {
	var deleted int
	err := NewDeleteFishingDay(&fakeFishingDay{
		findByID:   func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil },
		hasCatches: func(int) (bool, error) { return false, nil },
		delete:     func(id int) error { deleted = id; return nil },
	}).DeleteFishingDay(4)
	assertNoError(t, err)
	assertEqual(t, deleted, 4)

	err = NewDeleteFishingDay(&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) {
		return model.FishingDayModel{}, errBoom
	}}).DeleteFishingDay(4)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteFishingDay(&fakeFishingDay{
		findByID:   func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil },
		hasCatches: func(int) (bool, error) { return true, nil },
	}).DeleteFishingDay(4)
	var inUse *errs.ErrInUse
	if !errors.As(err, &inUse) {
		t.Fatalf("quiere ErrInUse, obtenido %v", err)
	}
	assertEqual(t, inUse.Error(), "No se puede eliminar el dia de pesca con id 4 porque tiene capturas asociadas.")

	err = NewDeleteFishingDay(&fakeFishingDay{
		findByID:   func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil },
		hasCatches: func(int) (bool, error) { return false, errBoom },
	}).DeleteFishingDay(4)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestEditFishingDayCatch(t *testing.T) {
	existing := sampleCatch()
	existing.Name = stringPtr("nombre previo")
	existing.Site = stringPtr("sitio previo")
	existing.BaitName = stringPtr("cebo previo")
	var updated model.FishingDayCatchModel
	id, err := NewEditFishingDayCatch(
		&fakeCatch{
			find:   func(int) (model.FishingDayCatchModel, error) { return existing, nil },
			update: func(in model.FishingDayCatchModel) (int, error) { updated = in; return 9, nil },
		},
		&fakeBait{exists: true},
	).EditFishingDayCatch(validEditCatchInput())
	assertNoError(t, err)
	assertEqual(t, id, 9)
	assertEqual(t, *updated.ID, 9)
	assertEqual(t, *updated.IDFishingDay, 4)
	assertEqual(t, *updated.Name, "nombre previo")
	assertEqual(t, *updated.Site, "sitio previo")
	assertEqual(t, *updated.BaitName, "cebo previo")
	assertEqual(t, *updated.Caught, false)

	invalid := []struct {
		name   string
		mutate func(*model.InEditFishingDayCatchModel)
	}{
		{"id", func(in *model.InEditFishingDayCatchModel) { in.IDFishingDayCatch = nil }},
		{"fishId", func(in *model.InEditFishingDayCatchModel) { in.FishID = intPtr(0) }},
		{"notes", func(in *model.InEditFishingDayCatchModel) { in.Notes = stringPtr("") }},
		{"weight", func(in *model.InEditFishingDayCatchModel) { in.Weight = nil }},
		{"latitude", func(in *model.InEditFishingDayCatchModel) { in.Latitude = nil }},
		{"longitude", func(in *model.InEditFishingDayCatchModel) { in.Longitude = nil }},
		{"latitudeImg", func(in *model.InEditFishingDayCatchModel) { in.LatitudeImg = nil }},
		{"longitudeImg", func(in *model.InEditFishingDayCatchModel) { in.LongitudeImg = nil }},
		{"idBait", func(in *model.InEditFishingDayCatchModel) { in.IDBait = nil }},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			input := validEditCatchInput()
			tc.mutate(&input)
			_, err := NewEditFishingDayCatch(&fakeCatch{}, &fakeBait{}).EditFishingDayCatch(input)
			assertErrorIs(t, err, errs.ErrInvalidFishing)
		})
	}

	badTime := validEditCatchInput()
	badTime.SightingTime = stringPtr("99:00")
	_, err = NewEditFishingDayCatch(&fakeCatch{}, &fakeBait{}).EditFishingDayCatch(badTime)
	assertErrorIs(t, err, errs.ErrInvalidTime)

	_, err = NewEditFishingDayCatch(&fakeCatch{}, &fakeBait{}).EditFishingDayCatch(validEditCatchInput())
	assertErrorIs(t, err, errs.ErrNotFound)

	_, err = NewEditFishingDayCatch(&fakeCatch{}, &fakeBait{existsErr: errBoom}).EditFishingDayCatch(validEditCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewEditFishingDayCatch(&fakeCatch{}, &fakeBait{exists: true}).EditFishingDayCatch(validEditCatchInput())
	assertErrorIs(t, err, errs.ErrNotFound)

	_, err = NewEditFishingDayCatch(
		&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) { return model.FishingDayCatchModel{}, errBoom }},
		&fakeBait{exists: true},
	).EditFishingDayCatch(validEditCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewEditFishingDayCatch(
		&fakeCatch{
			find:   func(int) (model.FishingDayCatchModel, error) { return existing, nil },
			update: func(model.FishingDayCatchModel) (int, error) { return 0, errBoom },
		},
		&fakeBait{exists: true},
	).EditFishingDayCatch(validEditCatchInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetFishingDayCatch(t *testing.T) {
	want := sampleCatch()
	got, err := NewGetFishingDayCatch(&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) {
		return want, nil
	}}).FindByID(9)
	assertNoError(t, err)
	assertEqual(t, got, want)

	_, err = NewGetFishingDayCatch(&fakeCatch{}).FindByID(9)
	assertErrorIs(t, err, errs.ErrNotFound)

	_, err = NewGetFishingDayCatch(&fakeCatch{find: func(int) (model.FishingDayCatchModel, error) {
		return model.FishingDayCatchModel{}, errBoom
	}}).FindByID(9)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetFishingDayByID(t *testing.T) {
	wantWind := []model.WindConditionsModel{{Wind: intPtr(10)}}
	got, err := NewGetFishingDayByID(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeWindByDays{get: func(input model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error) {
			want := sampleWeekRequest()
			want.IDWindguru = intPtr(11)
			assertEqual(t, input, want)
			return model.Page[model.WindConditionsModel]{Content: wantWind}, nil
		}},
	).FindByID(4)
	assertNoError(t, err)
	assertEqual(t, got.WindConditions, wantWind)

	_, err = NewGetFishingDayByID(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return model.FishingDayModel{}, errBoom }},
		&fakeWindByDays{},
	).FindByID(4)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	noGeo := sampleFishingDay()
	noGeo.GeographicalLocation = nil
	_, err = NewGetFishingDayByID(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return noGeo, nil }},
		&fakeWindByDays{},
	).FindByID(4)
	if err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("quiere error interno, obtenido %v", err)
	}

	_, err = NewGetFishingDayByID(
		&fakeFishingDay{findByID: func(int) (model.FishingDayModel, error) { return sampleFishingDay(), nil }},
		&fakeWindByDays{get: func(model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error) {
			return model.Page[model.WindConditionsModel]{}, errBoom
		}},
	).FindByID(4)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchFishingDaysByFilters(t *testing.T) {
	page := model.PageRequest{Page: 1, Size: 10}
	want := model.Page[model.FishingDayDetailsModel]{
		Content: []model.FishingDayDetailsModel{{ID: intPtr(4)}}, Number: 1, Size: 10,
	}
	got, err := NewSearchFishingDaysByFilters(&fakeFishingDay{findFilters: func(zona string, gotPage model.PageRequest) (model.Page[model.FishingDayDetailsModel], error) {
		assertEqual(t, zona, "Santander")
		assertEqual(t, gotPage, page)
		return want, nil
	}}).FindByFilters("Santander", page)
	assertNoError(t, err)
	assertEqual(t, got, want)

	got, err = NewSearchFishingDaysByFilters(&fakeFishingDay{}).FindByFilters("x", page)
	assertNoError(t, err)
	assertEqual(t, got, emptyPage[model.FishingDayDetailsModel](page))

	_, err = NewSearchFishingDaysByFilters(&fakeFishingDay{findFilters: func(string, model.PageRequest) (model.Page[model.FishingDayDetailsModel], error) {
		return model.Page[model.FishingDayDetailsModel]{}, errBoom
	}}).FindByFilters("x", page)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchFishingDaysByYear(t *testing.T) {
	want := []model.FishingDayDetailsModel{{ID: intPtr(4)}}
	got, err := NewSearchFishingDaysByYear(&fakeFishingDay{findYear: func(year int) ([]model.FishingDayDetailsModel, error) {
		assertEqual(t, year, 2026)
		return want, nil
	}}).FindByYear(2026)
	assertNoError(t, err)
	assertEqual(t, got, want)

	got, err = NewSearchFishingDaysByYear(&fakeFishingDay{}).FindByYear(2026)
	assertNoError(t, err)
	assertEqual(t, got, []model.FishingDayDetailsModel{})

	_, err = NewSearchFishingDaysByYear(&fakeFishingDay{findYear: func(int) ([]model.FishingDayDetailsModel, error) {
		return nil, errBoom
	}}).FindByYear(2026)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}
