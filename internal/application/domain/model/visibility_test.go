package model

import "testing"

func boolPtr(value bool) *bool { return &value }

func TestResolveCaught(t *testing.T) {
	cases := []struct {
		name       string
		fishName   *string
		current    bool
		deepDive   bool
		rodFishing bool
	}{
		{"sepia", strPtr("Sepia"), true, false, true},
		{"lubina", strPtr("Lubina"), true, true, true},
		{"centollo false", strPtr("Centollo"), false, false, false},
		{"sepia false", strPtr("Sepia"), false, false, false},
		{"null", nil, true, true, true},
		{"spaces", strPtr("  PULPO  "), true, false, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ResolveCaughtForDeepDive(tc.fishName, tc.current); got != tc.deepDive {
				t.Errorf("ResolveCaughtForDeepDive = %t, quiere %t", got, tc.deepDive)
			}
			if got := ResolveCaughtForRodFishing(tc.fishName, tc.current); got != tc.rodFishing {
				t.Errorf("ResolveCaughtForRodFishing = %t, quiere %t", got, tc.rodFishing)
			}
		})
	}
}

func TestCatchVisibilityHelperDiving(t *testing.T) {
	fishings := []FishingModel{
		{Name: strPtr("Lubina"), Caught: boolPtr(true)},
		{Name: strPtr("Centollo"), Caught: boolPtr(true)},
		{Name: strPtr("PULPO"), Caught: boolPtr(true)},
		{Name: strPtr(" sepia "), Caught: boolPtr(true)},
		{Name: nil, Caught: boolPtr(true)},
	}

	CatchVisibilityHelper{}.ApplyToDiving(fishings)

	for i, want := range []bool{true, false, false, false, true} {
		if fishings[i].Caught == nil || *fishings[i].Caught != want {
			t.Errorf("fishing[%d].Caught = %v, quiere %t", i, fishings[i].Caught, want)
		}
	}
}

func TestCatchVisibilityHelperRodFishing(t *testing.T) {
	catches := []FishingDayCatchModel{
		{Name: strPtr("Lubina"), Caught: boolPtr(true)},
		{Name: strPtr("centollo"), Caught: boolPtr(true)},
		{Name: strPtr("pulpo"), Caught: boolPtr(true)},
		{Name: strPtr("sepia"), Caught: boolPtr(true)},
	}

	CatchVisibilityHelper{}.ApplyToRodFishing(catches)

	for i, want := range []bool{true, false, false, true} {
		if catches[i].Caught == nil || *catches[i].Caught != want {
			t.Errorf("catch[%d].Caught = %v, quiere %t", i, catches[i].Caught, want)
		}
	}
}
