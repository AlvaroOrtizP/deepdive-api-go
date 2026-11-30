package model

import "testing"

func strPtr(value string) *string { return &value }

func TestFishFieldNormalizer(t *testing.T) {
	fish := &FishModel{
		Name: "Lubina",
		FishDates: FishDates{
			FirstSighting:    nil,
			FirstLast:        strPtr(""),
			StartSeason:      strPtr("01/03"),
			EndSeason:        strPtr("NA"),
			FirstLifeWarning: nil,
		},
	}

	FishFieldNormalizer{}.NormalizeFish(fish)

	cases := []struct {
		name string
		got  *string
	}{
		{"firstSighting", fish.FirstSighting},
		{"firstLast", fish.FirstLast},
		{"endSeason", fish.EndSeason},
		{"firstLifeWarning", fish.FirstLifeWarning},
	}
	for _, tc := range cases {
		if tc.got == nil || *tc.got != NA {
			t.Errorf("%s = %v, quiere NA", tc.name, tc.got)
		}
	}
	if fish.StartSeason == nil || *fish.StartSeason != "01/03" {
		t.Errorf("startSeason = %v, quiere 01/03", fish.StartSeason)
	}
}

func TestNormalizePreservesNonBlankValues(t *testing.T) {
	fish := &InCreateFishModel{
		Name: "Lubina",
		FishDates: FishDates{
			FirstSighting:    strPtr(" na "),
			FirstLifeWarning: strPtr("  12/05  "),
		},
	}

	FishFieldNormalizer{}.NormalizeCreateFish(fish)

	if fish.FirstSighting == nil || *fish.FirstSighting != " na " {
		t.Errorf("firstSighting = %v, quiere conservar ' na '", fish.FirstSighting)
	}
	if fish.FirstLifeWarning == nil || *fish.FirstLifeWarning != "  12/05  " {
		t.Errorf("firstLifeWarning = %v, quiere conservar espacios", fish.FirstLifeWarning)
	}
}

func TestHasRealDate(t *testing.T) {
	cases := []struct {
		value *string
		want  bool
	}{
		{nil, false},
		{strPtr(""), false},
		{strPtr("NA"), false},
		{strPtr(" na "), false},
		{strPtr("20/05"), true},
	}

	for _, tc := range cases {
		if got := HasRealDate(tc.value); got != tc.want {
			t.Errorf("HasRealDate(%v) = %t, quiere %t", tc.value, got, tc.want)
		}
	}

	dates := FishDates{FirstSighting: strPtr("NA"), FirstLast: strPtr("20/08")}
	if !HasRealSightingDates(dates) {
		t.Fatal("HasRealSightingDates debe ser true con firstLast real")
	}
	if HasRealSightingDates(FishDates{FirstSighting: strPtr("NA")}) {
		t.Fatal("HasRealSightingDates debe ser false sin fechas reales")
	}
}
