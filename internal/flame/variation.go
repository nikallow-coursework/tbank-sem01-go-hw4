package flame

// variation requires a finite input point.
// It returns false for an undefined operation or an invalid intermediate value.
// True means the computation completed and the output may be non-finite.
// The calling Transformation checks whether the output point is finite.
type variation func(Point) (Point, bool)

// lookupVariation resolves an exact catalog name. Unknown names return nil and false.
func lookupVariation(name string) (variation, bool) {
	switch name {
	case "linear":
		return linear, true
	case "sinusoidal":
		return sinusoidal, true
	case "spherical":
		return spherical, true
	case "swirl":
		return swirl, true
	case "horseshoe":
		return horseshoe, true
	case "polar":
		return polar, true
	case "heart":
		return heart, true
	case "disk":
		return disk, true
	default:
		return nil, false
	}
}

// IsKnownVariation reports whether name exactly matches a supported variation.
func IsKnownVariation(name string) bool {
	_, ok := lookupVariation(name)
	return ok
}
