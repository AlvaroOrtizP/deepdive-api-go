// Package enum contiene los valores de los enums del dominio. Los numéricos
// coinciden con el SQL y con el contrato OpenAPI generado.
package enum

// Assessment equivale a AssessmentEnum (1..5).
type Assessment int

const (
	AssessmentVeryGood Assessment = 1
	AssessmentGood     Assessment = 2
	AssessmentFair     Assessment = 3
	AssessmentBad      Assessment = 4
	AssessmentVeryBad  Assessment = 5
)

// ValidAssessment indica si value está entre 1 y 5.
func ValidAssessment(value int) bool {
	return value >= int(AssessmentVeryGood) && value <= int(AssessmentVeryBad)
}

// FishGrass equivale a FishGrassEnum (1..3).
type FishGrass int

const (
	FishGrassNone   FishGrass = 1
	FishGrassMedium FishGrass = 2
	FishGrassHigh   FishGrass = 3
)

// ValidFishGrass indica si value está entre 1 y 3.
func ValidFishGrass(value int) bool {
	return value >= int(FishGrassNone) && value <= int(FishGrassHigh)
}

// Jellyfish equivale a PresenceOfJellyfishEnum (1..3).
type Jellyfish int

const (
	JellyfishNone    Jellyfish = 1
	JellyfishPresent Jellyfish = 2
	JellyfishMany    Jellyfish = 3
)

// ValidJellyfish indica si value está entre 1 y 3.
func ValidJellyfish(value int) bool {
	return value >= int(JellyfishNone) && value <= int(JellyfishMany)
}

// Plastic equivale a PresencePlasticEnum (1..4).
type Plastic int

const (
	PlasticNone   Plastic = 1
	PlasticLow    Plastic = 2
	PlasticMedium Plastic = 3
	PlasticHigh   Plastic = 4
)

// ValidPlastic indica si value está entre 1 y 4.
func ValidPlastic(value int) bool {
	return value >= int(PlasticNone) && value <= int(PlasticHigh)
}

// SeaBackground equivale a SeaBackgroundEnum (1..5).
type SeaBackground int

const (
	SeaBackgroundVeryGood SeaBackground = 1
	SeaBackgroundGood     SeaBackground = 2
	SeaBackgroundFair     SeaBackground = 3
	SeaBackgroundBad      SeaBackground = 4
	SeaBackgroundVeryBad  SeaBackground = 5
)

// ValidSeaBackground indica si value está entre 1 y 5.
func ValidSeaBackground(value int) bool {
	return value >= int(SeaBackgroundVeryGood) && value <= int(SeaBackgroundVeryBad)
}

// Visibility equivale a WaterVisibilityEnum (1..4).
type Visibility int

const (
	VisibilityVeryGood Visibility = 1
	VisibilityGood     Visibility = 2
	VisibilityBad      Visibility = 3
	VisibilityVeryBad  Visibility = 4
)

// ValidVisibility indica si value está entre 1 y 4.
func ValidVisibility(value int) bool {
	return value >= int(VisibilityVeryGood) && value <= int(VisibilityVeryBad)
}

// FishingLocationType son los valores textuales permitidos para una zona de pesca.
type FishingLocationType string

const (
	FishingLocationRIA  FishingLocationType = "RIA"
	FishingLocationDOCK FishingLocationType = "DOCK"
	FishingLocationSEA  FishingLocationType = "SEA"
)

// ValidFishingLocationType indica si value es RIA, DOCK o SEA.
func ValidFishingLocationType(value string) bool {
	switch FishingLocationType(value) {
	case FishingLocationRIA, FishingLocationDOCK, FishingLocationSEA:
		return true
	default:
		return false
	}
}
