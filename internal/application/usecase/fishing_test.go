package usecase

import (
	"errors"
	"testing"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func validFishingInput() model.FishingModel {
	return model.FishingModel{
		FishID:       intPtr(2),
		Caught:       boolPtr(true),
		Notes:        stringPtr("notas"),
		Weight:       floatPtr(1.5),
		Latitude:     floatPtr(43.5),
		Longitude:    floatPtr(-3.8),
		LatitudeImg:  floatPtr(10),
		LongitudeImg: floatPtr(20),
		IDDiveDay:    intPtr(3),
		SightingTime: stringPtr("10:30"),
	}
}

func TestCreateFishing(t *testing.T) {
	var saved model.FishingModel
	var registered model.RegisterFishSightingInput
	id, err := NewCreateFishing(
		&fakeFishing{save: func(input model.FishingModel) (int, error) {
			saved = input
			return 12, nil
		}},
		&fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeSightingService{register: func(input model.RegisterFishSightingInput) error {
			registered = input
			return nil
		}},
	).CreateFishing(validFishingInput())
	assertNoError(t, err)
	assertEqual(t, id, 12)
	assertEqual(t, saved.ID, (*int)(nil))
	assertEqual(t, *saved.IDDiveDay, 3)
	assertEqual(t, *saved.Name, "Santander")
	assertEqual(t, *saved.Site, "Películos")
	assertEqual(t, *saved.GeographicalLocationID, 7)
	assertEqual(t, registered, model.RegisterFishSightingInput{FishID: 2, Date: "15/06"})

	invalid := []struct {
		name   string
		mutate func(*model.FishingModel)
	}{
		{"fishId nil", func(in *model.FishingModel) { in.FishID = nil }},
		{"fishId cero", func(in *model.FishingModel) { in.FishID = intPtr(0) }},
		{"notes blank", func(in *model.FishingModel) { in.Notes = stringPtr("  ") }},
		{"weight nil", func(in *model.FishingModel) { in.Weight = nil }},
		{"latitude nil", func(in *model.FishingModel) { in.Latitude = nil }},
		{"longitude nil", func(in *model.FishingModel) { in.Longitude = nil }},
		{"idDiveDay nil", func(in *model.FishingModel) { in.IDDiveDay = nil }},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			input := validFishingInput()
			tc.mutate(&input)
			_, err := NewCreateFishing(&fakeFishing{}, &fakeDiveDayByID{}, &fakeSightingService{}).CreateFishing(input)
			assertErrorIs(t, err, errs.ErrInvalidFishing)
		})
	}

	badTime := validFishingInput()
	badTime.SightingTime = stringPtr("25:30")
	_, err = NewCreateFishing(&fakeFishing{}, &fakeDiveDayByID{}, &fakeSightingService{}).CreateFishing(badTime)
	assertErrorIs(t, err, errs.ErrInvalidTime)

	_, err = NewCreateFishing(&fakeFishing{}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) {
		return model.DiveDayModel{}, errBoom
	}}, &fakeSightingService{}).CreateFishing(validFishingInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	noGeo := sampleDiveDay()
	noGeo.GeographicalLocation = nil
	_, err = NewCreateFishing(&fakeFishing{}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) {
		return noGeo, nil
	}}, &fakeSightingService{}).CreateFishing(validFishingInput())
	if err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("quiere error interno, obtenido %v", err)
	}

	_, err = NewCreateFishing(&fakeFishing{save: func(model.FishingModel) (int, error) {
		return 0, errBoom
	}}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) {
		return sampleDiveDay(), nil
	}}, &fakeSightingService{}).CreateFishing(validFishingInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFishing(&fakeFishing{}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) {
		return sampleDiveDay(), nil
	}}, &fakeSightingService{register: func(model.RegisterFishSightingInput) error { return errBoom }}).CreateFishing(validFishingInput())
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestEditFishing(t *testing.T) {
	existing := model.FishingDetailsModel{
		ID:           intPtr(12),
		FishID:       intPtr(2),
		Notes:        stringPtr("anteriores"),
		Weight:       floatPtr(1),
		Latitude:     floatPtr(2),
		Longitude:    floatPtr(3),
		LatitudeImg:  floatPtr(4),
		LongitudeImg: floatPtr(5),
		SightingTime: stringPtr("09:00"),
	}
	input := model.InEditFishingModel{
		FishingID: intPtr(12), IDDiveDay: intPtr(3), FishID: intPtr(2),
		Caught: boolPtr(false), Notes: nil, Weight: floatPtr(2.5),
	}
	fish := model.FishModel{ID: intPtr(2), Name: "Centollo"}
	var updated model.FishingDetailsModel
	id, err := NewEditFishing(
		&fakeGetFishing{get: func(int) (model.FishingDetailsModel, error) { return existing, nil }},
		&fakeSearchFish{get: func(int) (model.FishModel, error) { return fish, nil }},
		&fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeFishing{update: func(in model.FishingDetailsModel) (int, error) {
			updated = in
			return 12, nil
		}},
	).EditFishing(input)
	assertNoError(t, err)
	assertEqual(t, id, 12)
	assertEqual(t, *updated.ID, 12)
	assertEqual(t, *updated.Notes, "anteriores")
	assertEqual(t, *updated.Weight, 2.5)
	assertEqual(t, *updated.Caught, false)
	assertEqual(t, *updated.FishID, 2)
	assertEqual(t, *updated.DiveDayID, 3)
	assertEqual(t, *updated.SightingTime, "09:00")
	assertEqual(t, *updated.IDWindguruGeographicalLocation, 11)

	for _, mutate := range []func(*model.InEditFishingModel){
		func(in *model.InEditFishingModel) { in.FishingID = nil },
		func(in *model.InEditFishingModel) { in.IDDiveDay = intPtr(0) },
	} {
		bad := input
		mutate(&bad)
		_, err := NewEditFishing(&fakeGetFishing{}, &fakeSearchFish{}, &fakeDiveDayByID{}, &fakeFishing{}).EditFishing(bad)
		assertErrorIs(t, err, errs.ErrInvalidFishing)
	}

	_, err = NewEditFishing(&fakeGetFishing{get: func(int) (model.FishingDetailsModel, error) {
		return model.FishingDetailsModel{}, errBoom
	}}, &fakeSearchFish{}, &fakeDiveDayByID{}, &fakeFishing{}).EditFishing(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewEditFishing(&fakeGetFishing{get: func(int) (model.FishingDetailsModel, error) { return existing, nil }},
		&fakeSearchFish{get: func(int) (model.FishModel, error) { return model.FishModel{}, errBoom }},
		&fakeDiveDayByID{}, &fakeFishing{}).EditFishing(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	noCaught := input
	noCaught.Caught = nil
	_, err = NewEditFishing(&fakeGetFishing{get: func(int) (model.FishingDetailsModel, error) { return existing, nil }},
		&fakeSearchFish{get: func(int) (model.FishModel, error) { return fish, nil }},
		&fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeFishing{}).EditFishing(noCaught)
	if err == nil || errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("quiere error interno, obtenido %v", err)
	}
}

func TestDeleteFishing(t *testing.T) {
	var deleted int
	var removed model.RegisterFishSightingInput
	fishing := model.FishingDetailsModel{ID: intPtr(12), FishID: intPtr(2), DiveDayID: intPtr(3)}
	err := NewDeleteFishing(
		&fakeFishing{
			getByID: func(int) (model.FishingDetailsModel, error) { return fishing, nil },
			delete:  func(id int) error { deleted = id; return nil },
		},
		&fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeSightingService{delete: func(fishID int, date string) error {
			removed = model.RegisterFishSightingInput{FishID: fishID, Date: date}
			return nil
		}},
	).DeleteFishingByID(12)
	assertNoError(t, err)
	assertEqual(t, deleted, 12)
	assertEqual(t, removed, model.RegisterFishSightingInput{FishID: 2, Date: "15/06"})

	_, getErr := (&fakeFishing{getByID: func(int) (model.FishingDetailsModel, error) {
		return model.FishingDetailsModel{}, errBoom
	}}).GetByID(12)
	if !errors.Is(getErr, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", getErr)
	}

	err = NewDeleteFishing(&fakeFishing{getByID: func(int) (model.FishingDetailsModel, error) {
		return fishing, nil
	}}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) {
		return model.DiveDayModel{}, errBoom
	}}, &fakeSightingService{}).DeleteFishingByID(12)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteFishing(&fakeFishing{
		getByID: func(int) (model.FishingDetailsModel, error) { return fishing, nil },
		delete:  func(int) error { return errBoom },
	}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeSightingService{}).DeleteFishingByID(12)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewDeleteFishing(&fakeFishing{
		getByID: func(int) (model.FishingDetailsModel, error) { return fishing, nil },
	}, &fakeDiveDayByID{find: func(int) (model.DiveDayModel, error) { return sampleDiveDay(), nil }},
		&fakeSightingService{delete: func(int, string) error { return errBoom }}).DeleteFishingByID(12)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetFishing(t *testing.T) {
	want := model.FishingDetailsModel{ID: intPtr(12)}
	got, err := NewGetFishing(&fakeFishing{getByID: func(int) (model.FishingDetailsModel, error) {
		return want, nil
	}}).GetFishingByID(12)
	assertNoError(t, err)
	assertEqual(t, got, want)

	_, err = NewGetFishing(&fakeFishing{getByID: func(int) (model.FishingDetailsModel, error) {
		return model.FishingDetailsModel{}, errBoom
	}}).GetFishingByID(12)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}
