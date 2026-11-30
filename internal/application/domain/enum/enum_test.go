package enum

import "testing"

func TestValidEnumerations(t *testing.T) {
	cases := []struct {
		name  string
		valid func(int) bool
		min   int
		max   int
	}{
		{"assessment", ValidAssessment, 1, 5},
		{"fish grass", ValidFishGrass, 1, 3},
		{"jellyfish", ValidJellyfish, 1, 3},
		{"plastic", ValidPlastic, 1, 4},
		{"sea background", ValidSeaBackground, 1, 5},
		{"visibility", ValidVisibility, 1, 4},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for value := tc.min; value <= tc.max; value++ {
				if !tc.valid(value) {
					t.Errorf("%d debe ser válido", value)
				}
			}
			for _, value := range []int{tc.min - 1, tc.max + 1, 0, 99, -1} {
				if tc.valid(value) {
					t.Errorf("%d no debe ser válido", value)
				}
			}
		})
	}
}

func TestFishingLocationTypeValues(t *testing.T) {
	if string(FishingLocationRIA) != "RIA" || string(FishingLocationDOCK) != "DOCK" || string(FishingLocationSEA) != "SEA" {
		t.Fatal("los valores de FishingLocationType deben ser RIA, DOCK y SEA")
	}

	for _, value := range []string{"RIA", "DOCK", "SEA"} {
		if !ValidFishingLocationType(value) {
			t.Errorf("%q debe ser válido", value)
		}
	}
	for _, value := range []string{"", "ria", "river", "SEA "} {
		if ValidFishingLocationType(value) {
			t.Errorf("%q no debe ser válido", value)
		}
	}
}
