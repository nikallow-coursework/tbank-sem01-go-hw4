package flame

// RGB represents a color with components in [0, 1].
type RGB struct {
	R, G, B float64
}

// IsValid reports whether all three components are in [0, 1].
func (c RGB) IsValid() bool {
	return isUnitInterval(c.R) && isUnitInterval(c.G) && isUnitInterval(c.B)
}

func isUnitInterval(value float64) bool {
	return value >= 0 && value <= 1
}
