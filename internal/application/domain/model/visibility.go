package model

import "strings"

var divingHiddenSpecies = map[string]struct{}{
	"centollo": {},
	"pulpo":    {},
	"sepia":    {},
}

var rodFishingHiddenSpecies = map[string]struct{}{
	"centollo": {},
	"pulpo":    {},
}

// CatchVisibilityHelper porta la regla Q11 del baseline: ciertas especies se
// ocultan marcando caught=false en las respuestas de buceo y de pesca de caña.
type CatchVisibilityHelper struct{}

// ResolveCaughtForDeepDive equivale a resolveCaughtForDeepDive de Java.
func ResolveCaughtForDeepDive(name *string, current bool) bool {
	return current && !isHiddenSpecies(name, divingHiddenSpecies)
}

// ResolveCaughtForRodFishing equivale a resolveCaughtForRodFishing de Java.
func ResolveCaughtForRodFishing(name *string, current bool) bool {
	return current && !isHiddenSpecies(name, rodFishingHiddenSpecies)
}

// ApplyToDiving aplica la regla de buceo (centollo, pulpo y sepia).
func (CatchVisibilityHelper) ApplyToDiving(fishings []FishingModel) {
	for i := range fishings {
		if fishings[i].Caught == nil {
			continue
		}
		visible := ResolveCaughtForDeepDive(fishings[i].Name, *fishings[i].Caught)
		fishings[i].Caught = &visible
	}
}

// ApplyToRodFishing aplica la regla de pesca de caña (centollo y pulpo).
func (CatchVisibilityHelper) ApplyToRodFishing(catches []FishingDayCatchModel) {
	for i := range catches {
		if catches[i].Caught == nil {
			continue
		}
		visible := ResolveCaughtForRodFishing(catches[i].Name, *catches[i].Caught)
		catches[i].Caught = &visible
	}
}

func isHiddenSpecies(name *string, species map[string]struct{}) bool {
	if name == nil {
		return false
	}
	_, ok := species[strings.ToLower(strings.TrimSpace(*name))]
	return ok
}
