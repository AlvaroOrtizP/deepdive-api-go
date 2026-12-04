package mapper

import (
	"sort"
	"strconv"

	"deepdive-api/internal/application/domain/model"
)

type BaitResponse struct {
	ID   *int    `json:"id"`
	Name *string `json:"name"`
}

type ConfigurationResponse struct {
	Active     bool    `json:"active"`
	ID         *int    `json:"id"`
	IDAemet    *string `json:"idAemet"`
	IDWindguru *int    `json:"idWindguru"`
}

type PageConfigurationResponse struct {
	Content       []ConfigurationResponse `json:"content"`
	Number        int                     `json:"number"`
	Size          int                     `json:"size"`
	TotalElements int                     `json:"totalElements"`
	TotalPages    int                     `json:"totalPages"`
}

type DiveDayResponse struct {
	Assessment *string `json:"assessment"`
	Date       *string `json:"date"`
	ID         *int    `json:"id"`
	Site       *string `json:"site"`
}

type PageDiveDayResponse struct {
	Content       []DiveDayResponse `json:"content"`
	Number        int               `json:"number"`
	Size          int               `json:"size"`
	TotalElements int               `json:"totalElements"`
	TotalPages    int               `json:"totalPages"`
}

type FishingDayResponse struct {
	Assessment *string `json:"assessment"`
	Date       *string `json:"date"`
	ID         *int    `json:"id"`
	Site       *string `json:"site"`
}

type PageFishingDayResponse struct {
	Content       []FishingDayResponse `json:"content"`
	Number        int                  `json:"number"`
	Size          int                  `json:"size"`
	TotalElements int                  `json:"totalElements"`
	TotalPages    int                  `json:"totalPages"`
}

type GeographicalLocationResponse struct {
	ID         *int     `json:"id"`
	IDWindguru *int     `json:"idWindguru"`
	Latitude   *float64 `json:"latitude"`
	Longitude  *float64 `json:"longitude"`
	Name       *string  `json:"name"`
	Site       *string  `json:"site"`
	Zoom       *float64 `json:"zoom"`
}

type GetFishResponse struct {
	EndSeason        *string `json:"endSeason"`
	FirstLast        *string `json:"firstLast"`
	FirstLifeWarning *string `json:"firstLifeWarning"`
	FirstSighting    *string `json:"firstSighting"`
	ID               *int    `json:"id"`
	Name             *string `json:"name"`
	Site             *string `json:"site"`
	StartSeason      *string `json:"startSeason"`
}

type FishingLocationResponse struct {
	Latitude  *float64 `json:"latitude"`
	Longitude *float64 `json:"longitude"`
}

type GetFishDetailsResponse struct {
	FirstLast     *string                   `json:"firstLast"`
	FirstSighting *string                   `json:"firstSighting"`
	FishingList   []FishingLocationResponse `json:"fishingList"`
	ID            *int                      `json:"id"`
	Name          *string                   `json:"name"`
}

type FishingDetailsResponse struct {
	Caught           *bool    `json:"caught"`
	EndSeason        *string  `json:"endSeason"`
	FirstLast        *string  `json:"firstLast"`
	FirstLifeWarning *string  `json:"firstLifeWarning"`
	FirstSighting    *string  `json:"firstSighting"`
	FishID           *int     `json:"fishId"`
	GeographieID     *int     `json:"geographieId"`
	GeographieName   *string  `json:"geographieName"`
	GeographieSite   *string  `json:"geographieSite"`
	ID               *int     `json:"id"`
	Latitude         *float64 `json:"latitude"`
	LatitudeImg      *float64 `json:"latitudeImg"`
	Longitude        *float64 `json:"longitude"`
	LongitudeImg     *float64 `json:"longitudeImg"`
	Name             *string  `json:"name"`
	Notes            *string  `json:"notes"`
	SightingTime     *string  `json:"sightingTime"`
	Site             *string  `json:"site"`
	StartSeason      *string  `json:"startSeason"`
	Weight           *float64 `json:"weight"`
}

type FishingResponse struct {
	Caught       *bool    `json:"caught"`
	FishID       *int     `json:"fishId"`
	ID           *int     `json:"id"`
	Latitude     *float64 `json:"latitude"`
	LatitudeImg  *float64 `json:"latitudeImg"`
	Longitude    *float64 `json:"longitude"`
	LongitudeImg *float64 `json:"longitudeImg"`
	Name         *string  `json:"name"`
	NameFish     *string  `json:"nameFish"`
	Notes        *string  `json:"notes"`
	SightingTime *string  `json:"sightingTime"`
	Site         *string  `json:"site"`
	Weight       *float64 `json:"weight"`
}

type TideTableResponse struct {
	AfternoonHighTideHeight *string `json:"afternoonHighTideHeight"`
	AfternoonHighTideTime   *string `json:"afternoonHighTideTime"`
	AfternoonLowTideHeight  *string `json:"afternoonLowTideHeight"`
	AfternoonLowTideTime    *string `json:"afternoonLowTideTime"`
	Coefficient0H           *int    `json:"coefficient0H"`
	Coefficient12H          *int    `json:"coefficient12H"`
	Day                     *int    `json:"day"`
	Month                   *int    `json:"month"`
	MoonPhase               *int    `json:"moonPhase"`
	MorningHighTideHeight   *string `json:"morningHighTideHeight"`
	MorningHighTideTime     *string `json:"morningHighTideTime"`
	MorningLowTideHeight    *string `json:"morningLowTideHeight"`
	MorningLowTideTime      *string `json:"morningLowTideTime"`
	Site                    *int    `json:"site"`
	Year                    *int    `json:"year"`
}

type WindConditionResponse struct {
	ConditionCode        *int    `json:"conditionCode"`
	ConditionDescription *string `json:"conditionDescription"`
	Day                  *int    `json:"day"`
	DayOfYear            *int    `json:"dayOfYear"`
	EarthTemperature     *int    `json:"earthTemperature"`
	GustsOfWind          *int    `json:"gustsOfWind"`
	Month                *int    `json:"month"`
	Site                 *string `json:"site"`
	TimeOfDay            *int    `json:"timeOfDay"`
	WaterTemperature     *string `json:"waterTemperature"`
	WaveDirection        *string `json:"waveDirection"`
	WaveDirectionNM      *string `json:"waveDirectionNM"`
	WaveHeight           *string `json:"waveHeight"`
	WavePeriod           *int    `json:"wavePeriod"`
	Wind                 *int    `json:"wind"`
	WindDirection        *int    `json:"windDirection"`
	WindDirectionNM      *string `json:"windDirectionNM"`
	Year                 *int    `json:"year"`
}

type DiveDayDetailsResponse struct {
	Assessment                   *int                          `json:"assessment"`
	Beginning                    *string                       `json:"beginning"`
	Day                          *int                          `json:"day"`
	DiveDayID                    *int                          `json:"diveDayId"`
	End                          *string                       `json:"end"`
	FishGrass                    *int                          `json:"fishGrass"`
	FishingList                  []FishingResponse             `json:"fishingList"`
	GeographicalLocationResponse *GeographicalLocationResponse `json:"geographicalLocationResponse"`
	Jellyfish                    *int                          `json:"jellyfish"`
	Month                        *int                          `json:"month"`
	Notes                        *string                       `json:"notes"`
	PresencePlastic              *int                          `json:"presencePlastic"`
	SeaBackground                *int                          `json:"seaBackground"`
	TideTableResponse            *TideTableResponse            `json:"tideTableResponse"`
	Visibility                   *int                          `json:"visibility"`
	WindConditionsList           []WindConditionResponse       `json:"windConditionsList"`
	Year                         *int                          `json:"year"`
}

type FishingDayCatchResponse struct {
	Bait                   *string  `json:"bait"`
	Caught                 *bool    `json:"caught"`
	FishID                 *int     `json:"fishId"`
	GeographicalLocationID *int     `json:"geographicalLocationId"`
	ID                     *int     `json:"id"`
	IDBait                 *int     `json:"idBait"`
	IDFishingDay           *int     `json:"idFishingDay"`
	Latitude               *float64 `json:"latitude"`
	LatitudeImg            *float64 `json:"latitudeImg"`
	Longitude              *float64 `json:"longitude"`
	LongitudeImg           *float64 `json:"longitudeImg"`
	Name                   *string  `json:"name"`
	Notes                  *string  `json:"notes"`
	SightingTime           *string  `json:"sightingTime"`
	Site                   *string  `json:"site"`
	Weight                 *float64 `json:"weight"`
}

type FishingDayDetailsResponse struct {
	Assessment                   *int                          `json:"assessment"`
	Beginning                    *string                       `json:"beginning"`
	Catches                      []FishingDayCatchResponse     `json:"catches"`
	Day                          *int                          `json:"day"`
	End                          *string                       `json:"end"`
	FishingDayID                 *int                          `json:"fishingDayId"`
	FishingLocationType          *string                       `json:"fishingLocationType"`
	GeographicalLocationResponse *GeographicalLocationResponse `json:"geographicalLocationResponse"`
	Month                        *int                          `json:"month"`
	Notes                        *string                       `json:"notes"`
	TideTableResponse            *TideTableResponse            `json:"tideTableResponse"`
	WindConditionsList           []WindConditionResponse       `json:"windConditionsList"`
	Year                         *int                          `json:"year"`
}

type OutGetData struct {
	Day              *int     `json:"day"`
	DayOfYear        *int     `json:"dayOfYear"`
	Description1     *string  `json:"description1"`
	Description2     *string  `json:"description2"`
	EarthTemperature *int     `json:"earthTemperature"`
	F1               *int     `json:"f1"`
	F2               *int     `json:"f2"`
	GustsOfWind      *float64 `json:"gustsOfWind"`
	IDWindguru       *int     `json:"idWindguru"`
	Month            *int     `json:"month"`
	TimeOfDay        *string  `json:"timeOfDay"`
	WaterTemperature *string  `json:"waterTemperature"`
	WaveDirection    *int     `json:"waveDirection"`
	WaveHeight       *float64 `json:"waveHeight"`
	WavePeriod       *int     `json:"wavePeriod"`
	Wind             *int     `json:"wind"`
	WindDirection    *float64 `json:"windDirection"`
	Year             *int     `json:"year"`
}

type Pagination struct {
	IsEmpty          bool `json:"isEmpty"`
	IsFirst          bool `json:"isFirst"`
	IsLast           bool `json:"isLast"`
	Number           int  `json:"number"`
	NumberOfElements int  `json:"numberOfElements"`
	Size             int  `json:"size"`
	TotalElements    int  `json:"totalElements"`
	TotalPages       int  `json:"totalPages"`
}

type OutGetDataWeekResponse struct {
	Data       []OutGetData `json:"data"`
	Pagination Pagination   `json:"pagination"`
}

type OutGetDataMedia struct {
	Category            *string  `json:"category"`
	Day                 *int     `json:"day"`
	DayOfYear           *int     `json:"dayOfYear"`
	Description         *string  `json:"description"`
	F                   *int     `json:"f"`
	IDWindguru          *int     `json:"idWindguru"`
	MaxEarthTemperature *int     `json:"maxEarthTemperature"`
	MaxGustsOfWind      *float64 `json:"maxGustsOfWind"`
	MaxWaterTemperature *string  `json:"maxWaterTemperature"`
	MaxWaveHeight       *float64 `json:"maxWaveHeight"`
	MaxWavePeriod       *int     `json:"maxWavePeriod"`
	MaxWinter           *int     `json:"maxWinter"`
	MinEarthTemperature *int     `json:"minEarthTemperature"`
	MinGustsOfWind      *float64 `json:"minGustsOfWind"`
	MinWaterTemperature *string  `json:"minWaterTemperature"`
	MinWaveHeight       *float64 `json:"minWaveHeight"`
	MinWavePeriod       *int     `json:"minWavePeriod"`
	MinWinter           *int     `json:"minWinter"`
	Month               *int     `json:"month"`
	TimeOfDay           *int     `json:"timeOfDay"`
	WaveDirection       *int     `json:"waveDirection"`
	WindDirection       *float64 `json:"windDirection"`
	Year                *int     `json:"year"`
}

type OutGetDataWeekSummaryResponse struct {
	Data []OutGetDataMedia `json:"data"`
}

func Baits(items []model.BaitModel) []BaitResponse {
	out := make([]BaitResponse, 0, len(items))
	for _, it := range items {
		out = append(out, BaitResponse{ID: it.ID, Name: it.Name})
	}
	return out
}

func Configuration(m model.ConfigurationModel) ConfigurationResponse {
	return ConfigurationResponse{Active: m.Active, ID: m.ID, IDAemet: m.IDAemet, IDWindguru: m.IDWindguru}
}

func Configurations(items []model.ConfigurationModel) []ConfigurationResponse {
	out := make([]ConfigurationResponse, 0, len(items))
	for _, it := range items {
		out = append(out, Configuration(it))
	}
	return out
}

func PageConfigurations(page model.Page[model.ConfigurationModel]) PageConfigurationResponse {
	content := Configurations(page.Content)
	if content == nil {
		content = []ConfigurationResponse{}
	}
	return PageConfigurationResponse{Content: content, Number: page.Number, Size: page.Size, TotalElements: page.TotalElements, TotalPages: page.TotalPages}
}

func GeographicalLocation(m model.GeographicalLocationModel) GeographicalLocationResponse {
	name := m.Name
	site := m.Site
	return GeographicalLocationResponse{ID: m.ID, IDWindguru: m.IDWindguru, Latitude: m.Latitude, Longitude: m.Longitude, Name: &name, Site: &site, Zoom: m.Zoom}
}

func GeographicalLocations(items []model.GeographicalLocationModel) []GeographicalLocationResponse {
	out := make([]GeographicalLocationResponse, 0, len(items))
	for _, it := range items {
		out = append(out, GeographicalLocation(it))
	}
	return out
}

func FishList(items []model.FishModel) []GetFishResponse {
	out := make([]GetFishResponse, 0, len(items))
	for _, it := range items {
		name := it.Name
		site := it.Site
		out = append(out, GetFishResponse{EndSeason: it.EndSeason, FirstLast: it.FirstLast, FirstLifeWarning: it.FirstLifeWarning, FirstSighting: it.FirstSighting, ID: it.ID, Name: &name, Site: &site, StartSeason: it.StartSeason})
	}
	return out
}

func FishDetails(m model.FishDetailsModel) GetFishDetailsResponse {
	list := make([]FishingLocationResponse, 0, len(m.FishingList))
	for _, it := range m.FishingList {
		list = append(list, FishingLocationResponse{Latitude: it.Latitude, Longitude: it.Longitude})
	}
	return GetFishDetailsResponse{FirstLast: m.FirstLast, FirstSighting: m.FirstSighting, FishingList: list, ID: m.ID, Name: m.Name}
}

func FishingDetails(m model.FishingDetailsModel) FishingDetailsResponse {
	return FishingDetailsResponse{Caught: visibleCaught(m.Name, m.Caught, model.ResolveCaughtForDeepDive), EndSeason: m.EndSeason, FirstLast: m.FirstLast, FirstLifeWarning: m.FirstLifeWarning, FirstSighting: m.FirstSighting, FishID: m.FishID, GeographieID: m.GeographieID, GeographieName: m.GeographieName, GeographieSite: m.GeographiesSite, ID: m.ID, Latitude: m.Latitude, LatitudeImg: m.LatitudeImg, Longitude: m.Longitude, LongitudeImg: m.LongitudeImg, Name: m.Name, Notes: m.Notes, SightingTime: m.SightingTime, Site: m.Site, StartSeason: m.StartSeason, Weight: m.Weight}
}

// visibleCaught aplica el CatchVisibilityHelper de Java sin romper la
// semantica de nulos: si el modelo no trae caught, la respuesta tampoco.
func visibleCaught(name *string, caught *bool, resolve func(*string, bool) bool) *bool {
	if caught == nil {
		return nil
	}
	v := resolve(name, *caught)
	return &v
}

func DiveDayList(items []model.DiveDayDetailsModel) []DiveDayResponse {
	out := make([]DiveDayResponse, 0, len(items))
	for _, it := range items {
		out = append(out, DiveDayResponse{Assessment: it.Assessment, Date: it.Date, ID: it.ID, Site: it.Site})
	}
	return out
}

func PageDiveDays(page model.Page[model.DiveDayDetailsModel]) PageDiveDayResponse {
	content := DiveDayList(page.Content)
	if content == nil {
		content = []DiveDayResponse{}
	}
	return PageDiveDayResponse{Content: content, Number: page.Number, Size: page.Size, TotalElements: page.TotalElements, TotalPages: page.TotalPages}
}

func FishingDayList(items []model.FishingDayDetailsModel) []FishingDayResponse {
	out := make([]FishingDayResponse, 0, len(items))
	for _, it := range items {
		out = append(out, FishingDayResponse{Assessment: it.Assessment, Date: it.Date, ID: it.ID, Site: it.Site})
	}
	return out
}

func PageFishingDays(page model.Page[model.FishingDayDetailsModel]) PageFishingDayResponse {
	content := FishingDayList(page.Content)
	if content == nil {
		content = []FishingDayResponse{}
	}
	return PageFishingDayResponse{Content: content, Number: page.Number, Size: page.Size, TotalElements: page.TotalElements, TotalPages: page.TotalPages}
}

func TideTable(m *model.TideTableModel) *TideTableResponse {
	if m == nil {
		return nil
	}
	return &TideTableResponse{AfternoonHighTideHeight: m.AfternoonHighTideHeight, AfternoonHighTideTime: m.AfternoonHighTideTime, AfternoonLowTideHeight: m.AfternoonLowTideHeight, AfternoonLowTideTime: m.AfternoonLowTideTime, Coefficient0H: m.Coefficient0H, Coefficient12H: m.Coefficient12H, Day: m.Day, Month: m.Month, MoonPhase: m.MoonPhase, MorningHighTideHeight: m.MorningHighTideHeight, MorningHighTideTime: m.MorningHighTideTime, MorningLowTideHeight: m.MorningLowTideHeight, MorningLowTideTime: m.MorningLowTideTime, Site: nil, Year: m.Year}
}

func DiveDayDetails(m model.DiveDayModel) DiveDayDetailsResponse {
	fishingList := make([]FishingResponse, 0, len(m.FishingList))
	for _, f := range m.FishingList {
		fishingList = append(fishingList, FishingResponse{Caught: visibleCaught(f.Name, f.Caught, model.ResolveCaughtForDeepDive), FishID: f.FishID, ID: f.ID, Latitude: f.Latitude, LatitudeImg: f.LatitudeImg, Longitude: f.Longitude, LongitudeImg: f.LongitudeImg, Name: f.Name, NameFish: f.Name, Notes: f.Notes, SightingTime: f.SightingTime, Site: f.Site, Weight: f.Weight})
	}
	wind := make([]WindConditionResponse, 0, len(m.WindConditions))
	for _, w := range m.WindConditions {
		wind = append(wind, windConditionDive(w))
	}
	var geo *GeographicalLocationResponse
	if m.GeographicalLocation != nil {
		g := GeographicalLocation(*m.GeographicalLocation)
		geo = &g
	}
	return DiveDayDetailsResponse{Assessment: intPtr(m.Assessment), Beginning: strPtr(m.Beginning), Day: intPtr(m.Day), DiveDayID: m.ID, End: strPtr(m.End), FishGrass: intPtr(m.FishGrass), FishingList: fishingList, GeographicalLocationResponse: geo, Jellyfish: intPtr(m.Jellyfish), Month: intPtr(m.Month), Notes: m.Notes, PresencePlastic: intPtr(m.PresencePlastic), SeaBackground: intPtr(m.SeaBackground), TideTableResponse: TideTable(m.TideTable), Visibility: intPtr(m.Visibility), WindConditionsList: wind, Year: intPtr(m.Year)}
}

func formatNotes(notes *string) *string {
	if notes == nil {
		return nil
	}
	r := []rune(*notes)
	if len(r) > 34 {
		s := string(r[:35]) + "..."
		return &s
	}
	s := *notes
	return &s
}

func FishingDayCatch(m model.FishingDayCatchModel) FishingDayCatchResponse {
	return FishingDayCatchResponse{Bait: m.BaitName, Caught: visibleCaught(m.Name, m.Caught, model.ResolveCaughtForRodFishing), FishID: m.FishID, GeographicalLocationID: m.GeographicalLocationID, ID: m.ID, IDBait: m.IDBait, IDFishingDay: m.IDFishingDay, Latitude: m.Latitude, LatitudeImg: m.LatitudeImg, Longitude: m.Longitude, LongitudeImg: m.LongitudeImg, Name: m.Name, Notes: formatNotes(m.Notes), SightingTime: m.SightingTime, Site: m.Site, Weight: m.Weight}
}

func FishingDayDetails(m model.FishingDayModel) FishingDayDetailsResponse {
	catches := make([]FishingDayCatchResponse, 0, len(m.Catches))
	for _, c := range m.Catches {
		catches = append(catches, FishingDayCatch(c))
	}
	wind := make([]WindConditionResponse, 0, len(m.WindConditions))
	for _, w := range m.WindConditions {
		wind = append(wind, windConditionFishingDay(w))
	}
	var geo *GeographicalLocationResponse
	if m.GeographicalLocation != nil {
		g := GeographicalLocation(*m.GeographicalLocation)
		geo = &g
	}
	ft := m.FishingLocationType
	return FishingDayDetailsResponse{Assessment: intPtr(m.Assessment), Beginning: strPtr(m.Beginning), Catches: catches, Day: intPtr(m.Day), End: strPtr(m.End), FishingDayID: m.ID, FishingLocationType: &ft, GeographicalLocationResponse: geo, Month: intPtr(m.Month), Notes: m.Notes, TideTableResponse: TideTable(m.TideTable), WindConditionsList: wind, Year: intPtr(m.Year)}
}

func windConditionDive(w model.WindConditionsModel) WindConditionResponse {
	return windCondition(w, true)
}

func windConditionFishingDay(w model.WindConditionsModel) WindConditionResponse {
	return windCondition(w, false)
}

func windCondition(w model.WindConditionsModel, includeDerived bool) WindConditionResponse {
	g := int(w.GustsOfWind)
	gusts := &g
	wh := strconv.FormatFloat(w.WaveHeight, 'f', -1, 64)
	waveHeight := &wh
	var waterTemp *string
	if w.WaterTemperature != nil {
		s := strconv.Itoa(*w.WaterTemperature)
		waterTemp = &s
	}
	var waveDir *string
	if w.WaveDirection != nil {
		s := strconv.Itoa(*w.WaveDirection)
		waveDir = &s
	}
	var windDir *int
	if w.WindDirection != nil {
		v := int(*w.WindDirection)
		windDir = &v
	}
	resp := WindConditionResponse{ConditionCode: w.CodeCondition, ConditionDescription: w.ConditionDescription, Day: w.Day, DayOfYear: w.DayOfYear, EarthTemperature: w.EarthTemperature, GustsOfWind: gusts, Month: w.Month, Site: nil, TimeOfDay: w.Time, WaterTemperature: waterTemp, WaveDirection: waveDir, WaveDirectionNM: w.WaveDirectionNM, WaveHeight: waveHeight, WavePeriod: w.WavePeriod, Wind: w.Wind, WindDirection: windDir, WindDirectionNM: w.WindDirectionNM, Year: w.Year}
	if !includeDerived {
		resp.TimeOfDay = nil
		resp.ConditionCode = nil
		resp.WaveDirectionNM = nil
		resp.WindDirectionNM = nil
	}
	resp.Site = nil
	return resp
}

func OutGetDataWeek(page model.Page[model.WindConditionsModel]) OutGetDataWeekResponse {
	data := make([]OutGetData, 0, len(page.Content))
	for _, w := range page.Content {
		data = append(data, outGetData(w))
	}
	return OutGetDataWeekResponse{Data: data, Pagination: PaginationFromPage(page)}
}

func outGetData(w model.WindConditionsModel) OutGetData {
	var timeOfDay *string
	if w.Time != nil {
		s := strconv.Itoa(*w.Time)
		timeOfDay = &s
	}
	var waterTemp *string
	if w.WaterTemperature != nil {
		s := strconv.Itoa(*w.WaterTemperature)
		waterTemp = &s
	}
	gusts := w.GustsOfWind
	waveH := w.WaveHeight
	windDir := w.WindDirection
	return OutGetData{Day: w.Day, DayOfYear: w.DayOfYear, Description1: w.ConditionDescription, Description2: nil, EarthTemperature: w.EarthTemperature, F1: w.CodeCondition, F2: nil, GustsOfWind: &gusts, IDWindguru: w.IDWindguru, Month: w.Month, TimeOfDay: timeOfDay, WaterTemperature: waterTemp, WaveDirection: w.WaveDirection, WaveHeight: &waveH, WavePeriod: w.WavePeriod, Wind: w.Wind, WindDirection: windDir, Year: w.Year}
}

func PaginationFromPage[T any](page model.Page[T]) Pagination {
	numberOfElements := len(page.Content)
	isEmpty := numberOfElements == 0
	isFirst := page.Number == 0
	totalPages := page.TotalPages
	isLast := totalPages == 0 || page.Number >= totalPages-1
	return Pagination{IsEmpty: isEmpty, IsFirst: isFirst, IsLast: isLast, Number: page.Number, NumberOfElements: numberOfElements, Size: page.Size, TotalElements: page.TotalElements, TotalPages: page.TotalPages}
}

func OutGetDataWeekSummary(page model.Page[model.WindConditionsModel]) OutGetDataWeekSummaryResponse {
	groups := map[string][]model.WindConditionsModel{}
	keys := []string{}
	for _, w := range page.Content {
		key := summaryKey(w)
		if _, ok := groups[key]; !ok {
			keys = append(keys, key)
		}
		groups[key] = append(groups[key], w)
	}
	sort.SliceStable(keys, func(i, j int) bool {
		a := groups[keys[i]][0]
		b := groups[keys[j]][0]
		if v := cmpIntPtr(a.Year, b.Year); v != 0 {
			return v < 0
		}
		if v := cmpIntPtr(a.Month, b.Month); v != 0 {
			return v < 0
		}
		if v := cmpIntPtr(a.Day, b.Day); v != 0 {
			return v < 0
		}
		return blockOf(a.Time) < blockOf(b.Time)
	})
	out := make([]OutGetDataMedia, 0, len(keys))
	for _, k := range keys {
		out = append(out, summarizeGroup(groups[k]))
	}
	return OutGetDataWeekSummaryResponse{Data: out}
}

func summaryKey(w model.WindConditionsModel) string {
	return fmtInt(w.Year) + "-" + fmtInt(w.Month) + "-" + fmtInt(w.Day) + "-" + fmtInt(w.IDWindguru) + "-" + strconv.Itoa(blockOf(w.Time))
}

func blockOf(time *int) int {
	if time != nil && *time <= 12 {
		return 1
	}
	return 2
}

func summarizeGroup(items []model.WindConditionsModel) OutGetDataMedia {
	first := items[0]
	block := blockOf(first.Time)
	minWind, maxWind := minMaxInt(items, func(w model.WindConditionsModel) *int { return w.Wind })
	minGust, maxGust := minMaxFloat(items, func(w model.WindConditionsModel) float64 { return w.GustsOfWind })
	minWaveH, maxWaveH := minMaxFloat(items, func(w model.WindConditionsModel) float64 { return w.WaveHeight })
	minWaveP, maxWaveP := minMaxInt(items, func(w model.WindConditionsModel) *int { return w.WavePeriod })
	minEarth, maxEarth := minMaxInt(items, func(w model.WindConditionsModel) *int { return w.EarthTemperature })
	minWater, maxWater := minMaxInt(items, func(w model.WindConditionsModel) *int { return w.WaterTemperature })
	var minWaterS, maxWaterS *string
	if minWater != nil {
		s := strconv.Itoa(*minWater)
		minWaterS = &s
	}
	if maxWater != nil {
		s := strconv.Itoa(*maxWater)
		maxWaterS = &s
	}
	var waveDir *int
	var windDir *float64
	for _, it := range items {
		if waveDir == nil && it.WaveDirection != nil {
			v := *it.WaveDirection
			waveDir = &v
		}
		if windDir == nil && it.WindDirection != nil {
			v := *it.WindDirection
			windDir = &v
		}
	}
	return OutGetDataMedia{Category: nil, Day: first.Day, DayOfYear: first.DayOfYear, Description: first.ConditionDescription, F: first.CodeCondition, IDWindguru: first.IDWindguru, MaxEarthTemperature: maxEarth, MaxGustsOfWind: maxGust, MaxWaterTemperature: maxWaterS, MaxWaveHeight: maxWaveH, MaxWavePeriod: maxWaveP, MaxWinter: maxWind, MinEarthTemperature: minEarth, MinGustsOfWind: minGust, MinWaterTemperature: minWaterS, MinWaveHeight: minWaveH, MinWavePeriod: minWaveP, MinWinter: minWind, Month: first.Month, TimeOfDay: &block, WaveDirection: waveDir, WindDirection: windDir, Year: first.Year}
}

func minMaxInt(items []model.WindConditionsModel, f func(model.WindConditionsModel) *int) (*int, *int) {
	var minV, maxV *int
	for _, it := range items {
		v := f(it)
		if v == nil {
			continue
		}
		vv := *v
		if minV == nil || vv < *minV {
			tmp := vv
			minV = &tmp
		}
		if maxV == nil || vv > *maxV {
			tmp := vv
			maxV = &tmp
		}
	}
	return minV, maxV
}

func minMaxFloat(items []model.WindConditionsModel, f func(model.WindConditionsModel) float64) (*float64, *float64) {
	var minV, maxV *float64
	for _, it := range items {
		vv := f(it)
		if minV == nil || vv < *minV {
			tmp := vv
			minV = &tmp
		}
		if maxV == nil || vv > *maxV {
			tmp := vv
			maxV = &tmp
		}
	}
	return minV, maxV
}

func fmtInt(v *int) string {
	if v == nil {
		return "0"
	}
	return strconv.Itoa(*v)
}

func cmpIntPtr(a, b *int) int {
	av, bv := 0, 0
	if a != nil {
		av = *a
	}
	if b != nil {
		bv = *b
	}
	switch {
	case av < bv:
		return -1
	case av > bv:
		return 1
	default:
		return 0
	}
}

func intPtr(v int) *int       { return &v }
func strPtr(v string) *string { return &v }
