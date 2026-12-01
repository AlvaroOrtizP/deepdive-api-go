package usecase

import (
	"errors"
	"testing"

	"deepdive-api/internal/application/domain/model"
)

func TestRegisterFishSighting(t *testing.T) {
	var saved model.FishSightingModel
	var recalculated int
	u := NewRegisterFishSighting(
		&fakeSighting{save: func(in model.FishSightingModel) (model.FishSightingModel, error) {
			saved = in
			return in, nil
		}},
		&fakeFish{getByID: func(int) (model.FishModel, error) {
			recalculated = 2
			return model.FishModel{ID: intPtr(2)}, nil
		}},
	)
	err := u.RegisterSighting(model.RegisterFishSightingInput{FishID: 2, Date: "15/06"})
	assertNoError(t, err)
	assertEqual(t, saved.FishID, 2)
	assertEqual(t, saved.SightingDate, "15/06")
	assertEqual(t, recalculated, 2)

	err = NewRegisterFishSighting(&fakeSighting{save: func(model.FishSightingModel) (model.FishSightingModel, error) {
		return model.FishSightingModel{}, errBoom
	}}, &fakeFish{}).RegisterSighting(model.RegisterFishSightingInput{FishID: 2, Date: "15/06"})
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestRecalculateFishSightings(t *testing.T) {
	sightings := []model.FishSightingModel{
		{SightingDate: "20/12"},
		{SightingDate: "05/01"},
		{SightingDate: "10/06"},
	}
	var updated model.FishModel
	u := NewRegisterFishSighting(
		&fakeSighting{findAll: func(int) ([]model.FishSightingModel, error) { return sightings, nil }},
		&fakeFish{
			getByID: func(int) (model.FishModel, error) {
				return model.FishModel{ID: intPtr(2), Name: "Centollo", Site: "Películos"}, nil
			},
			update: func(fish model.FishModel) (model.FishModel, error) { updated = fish; return fish, nil },
		},
	)
	assertNoError(t, u.RecalculateFishSightings(2))
	assertEqual(t, *updated.FirstSighting, "05/01")
	assertEqual(t, *updated.FirstLast, "20/12")
	assertEqual(t, updated.Name, "Centollo")
	assertEqual(t, updated.Site, "Películos")

	_, err := (&fakeSighting{findAll: func(int) ([]model.FishSightingModel, error) {
		return nil, errBoom
	}}).FindByFishIDOrderBySightingDateAsc(2)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	updateCalls := 0
	assertNoError(t, NewRegisterFishSighting(
		&fakeSighting{findAll: func(int) ([]model.FishSightingModel, error) { return nil, nil }},
		&fakeFish{
			getByID: func(int) (model.FishModel, error) {
				return model.FishModel{ID: intPtr(2), FirstSighting: stringPtr("01/01")}, nil
			},
			update: func(model.FishModel) (model.FishModel, error) { updateCalls++; return model.FishModel{}, nil },
		},
	).RecalculateFishSightings(2))
	assertEqual(t, updateCalls, 0)

	err = NewRegisterFishSighting(
		&fakeSighting{findAll: func(int) ([]model.FishSightingModel, error) { return sightings, nil }},
		&fakeFish{getByID: func(int) (model.FishModel, error) { return model.FishModel{}, errBoom }},
	).RecalculateFishSightings(2)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewRegisterFishSighting(
		&fakeSighting{findAll: func(int) ([]model.FishSightingModel, error) { return sightings, nil }},
		&fakeFish{
			getByID: func(int) (model.FishModel, error) { return model.FishModel{ID: intPtr(2)}, nil },
			update:  func(model.FishModel) (model.FishModel, error) { return model.FishModel{}, errBoom },
		},
	).RecalculateFishSightings(2)
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}

func TestDeleteSightingByFishIDAndDate(t *testing.T) {
	var deleted int
	var foundDate string
	err := NewRegisterFishSighting(
		&fakeSighting{
			find: func(fishID int, date string) (*model.FishSightingModel, error) {
				foundDate = date
				return &model.FishSightingModel{ID: intPtr(5), FishID: fishID, SightingDate: date}, nil
			},
			delete:  func(id int) error { deleted = id; return nil },
			findAll: func(int) ([]model.FishSightingModel, error) { return nil, nil },
		},
		&fakeFish{getByID: func(int) (model.FishModel, error) { return model.FishModel{ID: intPtr(2)}, nil }},
	).DeleteSightingByFishIDAndDate(2, "15/06")
	assertNoError(t, err)
	assertEqual(t, foundDate, "15/06")
	assertEqual(t, deleted, 5)

	deleteCalls := 0
	getCalls := 0
	assertNoError(t, NewRegisterFishSighting(
		&fakeSighting{
			find:    func(int, string) (*model.FishSightingModel, error) { return nil, nil },
			delete:  func(int) error { deleteCalls++; return nil },
			findAll: func(int) ([]model.FishSightingModel, error) { return nil, nil },
		},
		&fakeFish{getByID: func(int) (model.FishModel, error) {
			getCalls++
			return model.FishModel{ID: intPtr(2)}, nil
		}},
	).DeleteSightingByFishIDAndDate(2, "15/06"))
	assertEqual(t, deleteCalls, 0)
	assertEqual(t, getCalls, 1)

	err = NewRegisterFishSighting(
		&fakeSighting{find: func(int, string) (*model.FishSightingModel, error) { return nil, errBoom }},
		&fakeFish{},
	).DeleteSightingByFishIDAndDate(2, "15/06")
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewRegisterFishSighting(
		&fakeSighting{
			find: func(int, string) (*model.FishSightingModel, error) {
				return &model.FishSightingModel{ID: intPtr(5)}, nil
			},
			delete: func(int) error { return errBoom },
		},
		&fakeFish{},
	).DeleteSightingByFishIDAndDate(2, "15/06")
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}

	err = NewRegisterFishSighting(
		&fakeSighting{
			find:    func(int, string) (*model.FishSightingModel, error) { return nil, nil },
			findAll: func(int) ([]model.FishSightingModel, error) { return nil, errBoom },
		},
		&fakeFish{},
	).DeleteSightingByFishIDAndDate(2, "15/06")
	if !errors.Is(err, errBoom) {
		t.Fatalf("quiere errBoom, obtenido %v", err)
	}
}
