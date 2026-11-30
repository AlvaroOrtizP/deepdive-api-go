package port_test

import (
	"reflect"
	"testing"

	"deepdive-api/internal/application/port/driven"
	"deepdive-api/internal/application/port/driving"
)

func TestDrivingPorts(t *testing.T) {
	ports := []any{
		(*driving.RegisterFishSightingPort)(nil), (*driving.UploadImagePort)(nil), (*driving.GetBaitsPort)(nil),
		(*driving.CreateConfigurationPort)(nil), (*driving.DeleteConfigurationPort)(nil),
		(*driving.GetConfigurationListPort)(nil), (*driving.GetConfigurationPaginatedPort)(nil),
		(*driving.UpdateConfigurationPort)(nil),
		(*driving.CreateDiveDayPort)(nil), (*driving.DeleteDiveDayPort)(nil),
		(*driving.SearchDiveDaisByFiltersPort)(nil), (*driving.SearchDiveDayByIdPort)(nil),
		(*driving.SearchDiveDaysByYearPort)(nil), (*driving.UpdateDiveDayPort)(nil),
		(*driving.CreateFishPort)(nil), (*driving.EditFishPort)(nil), (*driving.GetFishDetailsPort)(nil),
		(*driving.GetFishListPort)(nil), (*driving.SearchFishPort)(nil),
		(*driving.CreateFishingPort)(nil), (*driving.DeleteFishingPort)(nil),
		(*driving.EditFishingPort)(nil), (*driving.GetFishingPort)(nil),
		(*driving.CreateFishingDayCatchPort)(nil), (*driving.CreateFishingDayPort)(nil),
		(*driving.DeleteFishingDayCatchPort)(nil), (*driving.DeleteFishingDayPort)(nil),
		(*driving.EditFishingDayCatchPort)(nil), (*driving.GetFishingDayCatchPort)(nil),
		(*driving.GetFishingDayPort)(nil), (*driving.SearchFishingDaysByFiltersPort)(nil),
		(*driving.SearchFishingDaysByYearPort)(nil),
		(*driving.CreateGeographicalLocationPort)(nil), (*driving.DeleteGeographicalLocationPort)(nil),
		(*driving.EditGeographicalLocationPort)(nil), (*driving.SearchAllGeographicalPort)(nil),
		(*driving.SearchGeographicalByFiltersPort)(nil), (*driving.SearchGeographicalByIdPort)(nil),
		(*driving.GetTideTableByIdPort)(nil), (*driving.GetDeepDiveByDaysPort)(nil),
	}

	if len(ports) != 40 {
		t.Fatalf("hay %d puertos driving, quiere 40", len(ports))
	}
	for _, port := range ports {
		typ := reflect.TypeOf(port).Elem()
		if typ.Kind() != reflect.Interface || typ.NumMethod() == 0 {
			t.Errorf("%s no es una interfaz con métodos", typ.Name())
		}
	}
}

func TestDrivenPorts(t *testing.T) {
	ports := []any{
		(*driven.Bait)(nil), (*driven.Configuration)(nil), (*driven.DiveDay)(nil),
		(*driven.Fish)(nil), (*driven.Fishing)(nil), (*driven.FishingDayCatch)(nil),
		(*driven.FishingDay)(nil), (*driven.FishSighting)(nil),
		(*driven.GeographicalLocation)(nil), (*driven.SupabaseStorage)(nil),
		(*driven.TideTable)(nil), (*driven.WindConditionsDatasource)(nil),
	}

	if len(ports) != 12 {
		t.Fatalf("hay %d puertos driven, quiere 12", len(ports))
	}
	for _, port := range ports {
		typ := reflect.TypeOf(port).Elem()
		if typ.Kind() != reflect.Interface || typ.NumMethod() == 0 {
			t.Errorf("%s no es una interfaz con métodos", typ.Name())
		}
	}
}
