package usecase

import (
	"errors"
	"mime/multipart"
	"reflect"
	"testing"

	"deepdive-api/internal/application/domain/model"
)

var errBoom = errors.New("boom")

func assertNoError(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
}

func assertErrorIs(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("quiere error %v, obtenido %v", target, err)
	}
}

func assertEqual[T any](t *testing.T, got, want T) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("quiere %#v, obtenido %#v", want, got)
	}
}

type fakeBait struct {
	all         []model.BaitModel
	allErr      error
	exists      bool
	existsErr   error
	existsCalls int
}

func (f *fakeBait) GetAllBaits() ([]model.BaitModel, error) { return f.all, f.allErr }

func (f *fakeBait) ExistsByID(int) (bool, error) {
	f.existsCalls++
	return f.exists, f.existsErr
}

type fakeConfiguration struct {
	getAll  func() ([]model.ConfigurationModel, error)
	findAll func(model.PageRequest) (model.Page[model.ConfigurationModel], error)
	getByID func(int) (model.ConfigurationModel, error)
	save    func(model.ConfigurationModel) (model.ConfigurationModel, error)
	update  func(int, model.ConfigurationModel) (model.ConfigurationModel, error)
	has     func(int) (bool, error)
	delete  func(int) error
}

func (f *fakeConfiguration) GetAllConfigurationList() ([]model.ConfigurationModel, error) {
	if f.getAll != nil {
		return f.getAll()
	}
	return nil, nil
}

func (f *fakeConfiguration) FindAll(page model.PageRequest) (model.Page[model.ConfigurationModel], error) {
	if f.findAll != nil {
		return f.findAll(page)
	}
	return model.Page[model.ConfigurationModel]{}, nil
}

func (f *fakeConfiguration) GetByID(id int) (model.ConfigurationModel, error) {
	if f.getByID != nil {
		return f.getByID(id)
	}
	return model.ConfigurationModel{}, nil
}

func (f *fakeConfiguration) Save(configuration model.ConfigurationModel) (model.ConfigurationModel, error) {
	if f.save != nil {
		return f.save(configuration)
	}
	return configuration, nil
}

func (f *fakeConfiguration) Update(id int, configuration model.ConfigurationModel) (model.ConfigurationModel, error) {
	if f.update != nil {
		return f.update(id, configuration)
	}
	return configuration, nil
}

func (f *fakeConfiguration) HasDiveOrFishingDayRecords(id int) (bool, error) {
	if f.has != nil {
		return f.has(id)
	}
	return false, nil
}

func (f *fakeConfiguration) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeDiveDay struct {
	findByID    func(int) (model.DiveDayModel, error)
	save        func(model.InCreateDailyDivingModel, model.TideTableModel) (int, error)
	update      func(model.InUpdateDailyDivingModel, model.TideTableModel) (int, error)
	findFilters func(string, model.PageRequest) (model.Page[model.DiveDayDetailsModel], error)
	findYear    func(int) ([]model.DiveDayDetailsModel, error)
	hasFishing  func(int) (bool, error)
	delete      func(int) error
}

func (f *fakeDiveDay) FindByID(id int) (model.DiveDayModel, error) {
	if f.findByID != nil {
		return f.findByID(id)
	}
	return model.DiveDayModel{}, nil
}

func (f *fakeDiveDay) Save(input model.InCreateDailyDivingModel, tide model.TideTableModel) (int, error) {
	if f.save != nil {
		return f.save(input, tide)
	}
	return 0, nil
}

func (f *fakeDiveDay) Update(input model.InUpdateDailyDivingModel, tide model.TideTableModel) (int, error) {
	if f.update != nil {
		return f.update(input, tide)
	}
	return 0, nil
}

func (f *fakeDiveDay) FindByFilters(zona string, page model.PageRequest) (model.Page[model.DiveDayDetailsModel], error) {
	if f.findFilters != nil {
		return f.findFilters(zona, page)
	}
	return model.Page[model.DiveDayDetailsModel]{}, nil
}

func (f *fakeDiveDay) FindByYear(year int) ([]model.DiveDayDetailsModel, error) {
	if f.findYear != nil {
		return f.findYear(year)
	}
	return nil, nil
}

func (f *fakeDiveDay) HasFishingRecords(id int) (bool, error) {
	if f.hasFishing != nil {
		return f.hasFishing(id)
	}
	return false, nil
}

func (f *fakeDiveDay) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeFish struct {
	getAll              func() ([]model.FishModel, error)
	getByID             func(int) (model.FishModel, error)
	update              func(model.FishModel) (model.FishModel, error)
	save                func(model.FishModel) (model.FishModel, error)
	getDetails          func(int) (model.FishDetailsModel, error)
	existsByNameAndSite func(string, string) (bool, error)
}

func (f *fakeFish) GetAllFishList() ([]model.FishModel, error) {
	if f.getAll != nil {
		return f.getAll()
	}
	return nil, nil
}

func (f *fakeFish) GetByID(id int) (model.FishModel, error) {
	if f.getByID != nil {
		return f.getByID(id)
	}
	return model.FishModel{}, nil
}

func (f *fakeFish) Update(fish model.FishModel) (model.FishModel, error) {
	if f.update != nil {
		return f.update(fish)
	}
	return fish, nil
}

func (f *fakeFish) Save(fish model.FishModel) (model.FishModel, error) {
	if f.save != nil {
		return f.save(fish)
	}
	return fish, nil
}

func (f *fakeFish) GetFishDetailsByID(id int) (model.FishDetailsModel, error) {
	if f.getDetails != nil {
		return f.getDetails(id)
	}
	return model.FishDetailsModel{}, nil
}

func (f *fakeFish) ExistsByNameAndSite(name, site string) (bool, error) {
	if f.existsByNameAndSite != nil {
		return f.existsByNameAndSite(name, site)
	}
	return false, nil
}

type fakeFishing struct {
	save    func(model.FishingModel) (int, error)
	getByID func(int) (model.FishingDetailsModel, error)
	update  func(model.FishingDetailsModel) (int, error)
	delete  func(int) error
}

func (f *fakeFishing) Save(input model.FishingModel) (int, error) {
	if f.save != nil {
		return f.save(input)
	}
	return 0, nil
}

func (f *fakeFishing) GetByID(id int) (model.FishingDetailsModel, error) {
	if f.getByID != nil {
		return f.getByID(id)
	}
	return model.FishingDetailsModel{}, nil
}

func (f *fakeFishing) Update(existing model.FishingDetailsModel) (int, error) {
	if f.update != nil {
		return f.update(existing)
	}
	return 0, nil
}

func (f *fakeFishing) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeCatch struct {
	save   func(model.FishingDayCatchModel) (int, error)
	find   func(int) (model.FishingDayCatchModel, error)
	update func(model.FishingDayCatchModel) (int, error)
	delete func(int) error
}

func (f *fakeCatch) Save(input model.FishingDayCatchModel) (int, error) {
	if f.save != nil {
		return f.save(input)
	}
	return 0, nil
}

func (f *fakeCatch) FindByID(id int) (model.FishingDayCatchModel, error) {
	if f.find != nil {
		return f.find(id)
	}
	return model.FishingDayCatchModel{}, nil
}

func (f *fakeCatch) Update(input model.FishingDayCatchModel) (int, error) {
	if f.update != nil {
		return f.update(input)
	}
	return 0, nil
}

func (f *fakeCatch) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeFishingDay struct {
	findByID    func(int) (model.FishingDayModel, error)
	save        func(model.InCreateFishingDayModel, model.TideTableModel) (int, error)
	findFilters func(string, model.PageRequest) (model.Page[model.FishingDayDetailsModel], error)
	findYear    func(int) ([]model.FishingDayDetailsModel, error)
	hasCatches  func(int) (bool, error)
	delete      func(int) error
}

func (f *fakeFishingDay) FindByID(id int) (model.FishingDayModel, error) {
	if f.findByID != nil {
		return f.findByID(id)
	}
	return model.FishingDayModel{}, nil
}

func (f *fakeFishingDay) Save(input model.InCreateFishingDayModel, tide model.TideTableModel) (int, error) {
	if f.save != nil {
		return f.save(input, tide)
	}
	return 0, nil
}

func (f *fakeFishingDay) FindByFilters(zona string, page model.PageRequest) (model.Page[model.FishingDayDetailsModel], error) {
	if f.findFilters != nil {
		return f.findFilters(zona, page)
	}
	return model.Page[model.FishingDayDetailsModel]{}, nil
}

func (f *fakeFishingDay) FindByYear(year int) ([]model.FishingDayDetailsModel, error) {
	if f.findYear != nil {
		return f.findYear(year)
	}
	return nil, nil
}

func (f *fakeFishingDay) HasCatches(id int) (bool, error) {
	if f.hasCatches != nil {
		return f.hasCatches(id)
	}
	return false, nil
}

func (f *fakeFishingDay) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeSighting struct {
	save    func(model.FishSightingModel) (model.FishSightingModel, error)
	findAll func(int) ([]model.FishSightingModel, error)
	find    func(int, string) (*model.FishSightingModel, error)
	delete  func(int) error
}

func (f *fakeSighting) Save(sighting model.FishSightingModel) (model.FishSightingModel, error) {
	if f.save != nil {
		return f.save(sighting)
	}
	return sighting, nil
}

func (f *fakeSighting) FindByFishIDOrderBySightingDateAsc(fishID int) ([]model.FishSightingModel, error) {
	if f.findAll != nil {
		return f.findAll(fishID)
	}
	return nil, nil
}

func (f *fakeSighting) FindByFishIDAndSightingDate(fishID int, date string) (*model.FishSightingModel, error) {
	if f.find != nil {
		return f.find(fishID, date)
	}
	return nil, nil
}

func (f *fakeSighting) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeLocation struct {
	findByID     func(int) (model.GeographicalLocationModel, error)
	findNameSite func(string, string) (*model.GeographicalLocationModel, error)
	findAll      func() ([]model.GeographicalLocationModel, error)
	save         func(model.GeographicalLocationModel) (model.GeographicalLocationModel, error)
	delete       func(int) error
}

func (f *fakeLocation) FindByID(id int) (model.GeographicalLocationModel, error) {
	if f.findByID != nil {
		return f.findByID(id)
	}
	return model.GeographicalLocationModel{}, nil
}

func (f *fakeLocation) FindByNameAndSite(name, site string) (*model.GeographicalLocationModel, error) {
	if f.findNameSite != nil {
		return f.findNameSite(name, site)
	}
	return nil, nil
}

func (f *fakeLocation) FindAll() ([]model.GeographicalLocationModel, error) {
	if f.findAll != nil {
		return f.findAll()
	}
	return nil, nil
}

func (f *fakeLocation) Save(location model.GeographicalLocationModel) (model.GeographicalLocationModel, error) {
	if f.save != nil {
		return f.save(location)
	}
	return location, nil
}

func (f *fakeLocation) DeleteByID(id int) error {
	if f.delete != nil {
		return f.delete(id)
	}
	return nil
}

type fakeStorage struct {
	upload func(*multipart.FileHeader, string, string) (string, error)
}

func (f *fakeStorage) UploadImage(file *multipart.FileHeader, imageType, name string) (string, error) {
	if f.upload != nil {
		return f.upload(file, imageType, name)
	}
	return "", nil
}

type fakeTide struct {
	find func(model.TideTableIDModel) (model.TideTableModel, error)
}

func (f *fakeTide) FindByID(id model.TideTableIDModel) (model.TideTableModel, error) {
	if f.find != nil {
		return f.find(id)
	}
	return model.TideTableModel{}, nil
}

type fakeWind struct {
	get func(model.GetDataWeekRequestModel, bool) (model.Page[model.WindConditionsModel], error)
}

func (f *fakeWind) GetDeepDiveDataByDays(input model.GetDataWeekRequestModel, onlyImpares bool) (model.Page[model.WindConditionsModel], error) {
	if f.get != nil {
		return f.get(input, onlyImpares)
	}
	return model.Page[model.WindConditionsModel]{}, nil
}

type fakeGeoByID struct {
	find func(int) (*model.GeographicalLocationModel, error)
}

func (f *fakeGeoByID) FindByID(id int) (*model.GeographicalLocationModel, error) {
	if f.find != nil {
		return f.find(id)
	}
	return nil, nil
}

type fakeWindByDays struct {
	get func(model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error)
}

func (f *fakeWindByDays) GetDeepDiveDataByDays(input model.GetDataWeekRequestModel) (model.Page[model.WindConditionsModel], error) {
	if f.get != nil {
		return f.get(input)
	}
	return model.Page[model.WindConditionsModel]{}, nil
}

type fakeDiveDayByID struct {
	find func(int) (model.DiveDayModel, error)
}

func (f *fakeDiveDayByID) FindByID(id int) (model.DiveDayModel, error) {
	if f.find != nil {
		return f.find(id)
	}
	return model.DiveDayModel{}, nil
}

type fakeGetFishing struct {
	get func(int) (model.FishingDetailsModel, error)
}

func (f *fakeGetFishing) GetFishingByID(id int) (model.FishingDetailsModel, error) {
	if f.get != nil {
		return f.get(id)
	}
	return model.FishingDetailsModel{}, nil
}

type fakeSearchFish struct {
	get func(int) (model.FishModel, error)
}

func (f *fakeSearchFish) GetFishByID(id int) (model.FishModel, error) {
	if f.get != nil {
		return f.get(id)
	}
	return model.FishModel{}, nil
}

type fakeSightingService struct {
	register func(model.RegisterFishSightingInput) error
	recalc   func(int) error
	delete   func(int, string) error
}

func (f *fakeSightingService) RegisterSighting(input model.RegisterFishSightingInput) error {
	if f.register != nil {
		return f.register(input)
	}
	return nil
}

func (f *fakeSightingService) RecalculateFishSightings(fishID int) error {
	if f.recalc != nil {
		return f.recalc(fishID)
	}
	return nil
}

func (f *fakeSightingService) DeleteSightingByFishIDAndDate(fishID int, date string) error {
	if f.delete != nil {
		return f.delete(fishID, date)
	}
	return nil
}

func sampleLocation() model.GeographicalLocationModel {
	return model.GeographicalLocationModel{
		ID:         intPtr(7),
		IDWindguru: intPtr(11),
		Name:       "Santander",
		Site:       "Películos",
	}
}

func sampleTide() model.TideTableModel {
	return model.TideTableModel{Day: intPtr(15), Month: intPtr(6), Year: intPtr(2026), IDWindguru: intPtr(11)}
}

func sampleDiveDay() model.DiveDayModel {
	location := sampleLocation()
	return model.DiveDayModel{
		ID:                   intPtr(3),
		Day:                  15,
		Month:                6,
		Year:                 2026,
		Beginning:            "09:00",
		End:                  "13:00",
		IDGeographicLocation: 7,
		IDWindguru:           intPtr(11),
		GeographicalLocation: &location,
		TideTable:            func() *model.TideTableModel { t := sampleTide(); return &t }(),
	}
}

func sampleFishingDay() model.FishingDayModel {
	location := sampleLocation()
	return model.FishingDayModel{
		ID:                   intPtr(4),
		Day:                  15,
		Month:                6,
		Year:                 2026,
		IDGeographicLocation: 7,
		GeographicalLocation: &location,
		TideTable:            func() *model.TideTableModel { t := sampleTide(); return &t }(),
	}
}

func sampleCatch() model.FishingDayCatchModel {
	return model.FishingDayCatchModel{
		ID:           intPtr(9),
		FishID:       intPtr(2),
		IDFishingDay: intPtr(4),
		SightingTime: stringPtr("10:30"),
	}
}
