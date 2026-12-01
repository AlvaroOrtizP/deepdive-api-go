package usecase

import (
	"errors"
	"testing"

	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
)

func TestCreateFish(t *testing.T) {
	input := model.FishModel{
		Name:      "Centollo",
		Site:      "Películos",
		FishDates: model.FishDates{FirstSighting: stringPtr(" 01/06 "), FirstLast: nil},
	}
	var normalized model.FishModel
	var sightings []model.RegisterFishSightingInput
	repo := &fakeFish{
		existsByNameAndSite: func(name, site string) (bool, error) {
			assertEqual(t, name, "Centollo")
			assertEqual(t, site, "Películos")
			return false, nil
		},
		save: func(fish model.FishModel) (model.FishModel, error) {
			normalized = fish
			fish.ID = intPtr(5)
			return fish, nil
		},
	}
	got, err := NewCreateFish(repo, &fakeSightingService{
		register: func(input model.RegisterFishSightingInput) error {
			sightings = append(sightings, input)
			return nil
		},
	}).CreateFish(input)
	assertNoError(t, err)
	assertEqual(t, *got.ID, 5)
	assertEqual(t, *normalized.FirstSighting, " 01/06 ")
	assertEqual(t, *normalized.FirstLast, model.NA)
	assertEqual(t, *normalized.StartSeason, model.NA)
	assertEqual(t, *normalized.EndSeason, model.NA)
	assertEqual(t, *normalized.FirstLifeWarning, model.NA)
	assertEqual(t, sightings, []model.RegisterFishSightingInput{{FishID: 5, Date: " 01/06 "}})

	_, err = NewCreateFish(&fakeFish{
		existsByNameAndSite: func(string, string) (bool, error) { return true, nil },
	}, &fakeSightingService{}).CreateFish(input)
	var duplicate *errs.DuplicateFishError
	if !errors.As(err, &duplicate) {
		t.Fatalf("quiere DuplicateFishError, obtenido %v", err)
	}
	assertErrorIs(t, err, errs.ErrDuplicateFish)
	assertEqual(t, err.Error(), "Ya existe un pez con el nombre 'Centollo' en el sitio 'Películos'")

	_, err = NewCreateFish(&fakeFish{
		existsByNameAndSite: func(string, string) (bool, error) { return false, errBoom },
	}, &fakeSightingService{}).CreateFish(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFish(&fakeFish{
		save: func(model.FishModel) (model.FishModel, error) { return model.FishModel{}, errBoom },
	}, &fakeSightingService{}).CreateFish(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	_, err = NewCreateFish(&fakeFish{
		save: func(fish model.FishModel) (model.FishModel, error) { fish.ID = intPtr(5); return fish, nil },
	}, &fakeSightingService{register: func(model.RegisterFishSightingInput) error { return errBoom }}).CreateFish(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	noDates := model.FishModel{
		Name: "Lubo", Site: "Películos",
		FishDates: model.FishDates{
			FirstSighting: stringPtr("NA"), FirstLast: stringPtr("   "),
		},
	}
	registerCalls := 0
	_, err = NewCreateFish(&fakeFish{}, &fakeSightingService{
		register: func(model.RegisterFishSightingInput) error { registerCalls++; return nil },
	}).CreateFish(noDates)
	assertNoError(t, err)
	assertEqual(t, registerCalls, 0)
}

func TestEditFish(t *testing.T) {
	input := model.FishModel{ID: intPtr(5), Name: "Centollo"}
	var saved model.FishModel
	id, err := NewEditFish(&fakeFish{update: func(fish model.FishModel) (model.FishModel, error) {
		saved = fish
		fish.ID = intPtr(5)
		return fish, nil
	}}).EditFish(input)
	assertNoError(t, err)
	assertEqual(t, id, 5)
	assertEqual(t, *saved.FirstSighting, model.NA)

	_, err = NewEditFish(&fakeFish{update: func(model.FishModel) (model.FishModel, error) {
		return model.FishModel{}, errBoom
	}}).EditFish(input)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetFishDetails(t *testing.T) {
	want := model.FishDetailsModel{ID: intPtr(5), Name: stringPtr("Centollo")}
	got, err := NewGetFishDetails(&fakeFish{getDetails: func(id int) (model.FishDetailsModel, error) {
		assertEqual(t, id, 5)
		return want, nil
	}}).GetFishDetailsByID(5)
	assertNoError(t, err)
	assertEqual(t, got, want)

	_, err = NewGetFishDetails(&fakeFish{getDetails: func(int) (model.FishDetailsModel, error) {
		return model.FishDetailsModel{}, errBoom
	}}).GetFishDetailsByID(5)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestGetFishList(t *testing.T) {
	want := []model.FishModel{{ID: intPtr(5)}}
	got, err := NewGetFishList(&fakeFish{getAll: func() ([]model.FishModel, error) { return want, nil }}).GetAllFishList()
	assertNoError(t, err)
	assertEqual(t, got, want)

	_, err = NewGetFishList(&fakeFish{getAll: func() ([]model.FishModel, error) { return nil, errBoom }}).GetAllFishList()
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestSearchFish(t *testing.T) {
	want := model.FishModel{ID: intPtr(5), Name: "Centollo"}
	got, err := NewSearchFish(&fakeFish{getByID: func(id int) (model.FishModel, error) {
		assertEqual(t, id, 5)
		return want, nil
	}}).GetFishByID(5)
	assertNoError(t, err)
	assertEqual(t, got, want)

	_, err = NewSearchFish(&fakeFish{getByID: func(int) (model.FishModel, error) {
		return model.FishModel{}, errBoom
	}}).GetFishByID(5)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}
