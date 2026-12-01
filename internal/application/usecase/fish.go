package usecase

import (
	"deepdive-api/internal/application/domain/errs"
	"deepdive-api/internal/application/domain/model"
	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

// CreateFish implementa CreateFishPort.
type CreateFish struct {
	Fish      driven.Fish
	Sightings FishSightingService
}

var _ driving.CreateFishPort = (*CreateFish)(nil)

func NewCreateFish(fish driven.Fish, sightings FishSightingService) *CreateFish {
	return &CreateFish{Fish: fish, Sightings: sightings}
}

func (u *CreateFish) CreateFish(fish model.FishModel) (model.FishModel, error) {
	fishCopy := fish
	model.FishFieldNormalizer{}.NormalizeFish(&fishCopy)

	exists, err := u.Fish.ExistsByNameAndSite(fishCopy.Name, fishCopy.Site)
	if err != nil {
		return model.FishModel{}, err
	}
	if exists {
		return model.FishModel{}, errs.NewDuplicateFish(fishCopy.Name, fishCopy.Site)
	}

	saved, err := u.Fish.Save(fishCopy)
	if err != nil {
		return model.FishModel{}, err
	}

	for _, date := range []*string{fishCopy.FirstSighting, fishCopy.FirstLast} {
		if !model.HasRealDate(date) {
			continue
		}
		if err := u.Sightings.RegisterSighting(model.RegisterFishSightingInput{
			FishID: idValue(saved.ID),
			Date:   *date,
		}); err != nil {
			return model.FishModel{}, err
		}
	}
	return saved, nil
}

// EditFish implementa EditFishPort.
type EditFish struct {
	Fish driven.Fish
}

var _ driving.EditFishPort = (*EditFish)(nil)

func NewEditFish(fish driven.Fish) *EditFish {
	return &EditFish{Fish: fish}
}

func (u *EditFish) EditFish(fish model.FishModel) (int, error) {
	fishCopy := fish
	model.FishFieldNormalizer{}.NormalizeFish(&fishCopy)

	saved, err := u.Fish.Update(fishCopy)
	if err != nil {
		return 0, err
	}
	return idValue(saved.ID), nil
}

// GetFishDetails implementa GetFishDetailsPort.
type GetFishDetails struct {
	Fish driven.Fish
}

var _ driving.GetFishDetailsPort = (*GetFishDetails)(nil)

func NewGetFishDetails(fish driven.Fish) *GetFishDetails {
	return &GetFishDetails{Fish: fish}
}

func (u *GetFishDetails) GetFishDetailsByID(id int) (model.FishDetailsModel, error) {
	return u.Fish.GetFishDetailsByID(id)
}

// GetFishList implementa GetFishListPort.
type GetFishList struct {
	Fish driven.Fish
}

var _ driving.GetFishListPort = (*GetFishList)(nil)

func NewGetFishList(fish driven.Fish) *GetFishList {
	return &GetFishList{Fish: fish}
}

func (u *GetFishList) GetAllFishList() ([]model.FishModel, error) {
	return u.Fish.GetAllFishList()
}

// SearchFish implementa SearchFishPort.
type SearchFish struct {
	Fish driven.Fish
}

var _ driving.SearchFishPort = (*SearchFish)(nil)

func NewSearchFish(fish driven.Fish) *SearchFish {
	return &SearchFish{Fish: fish}
}

func (u *SearchFish) GetFishByID(id int) (model.FishModel, error) {
	return u.Fish.GetByID(id)
}
