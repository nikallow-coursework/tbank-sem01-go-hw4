package flame

// Affine represents a two-dimensional affine transformation.
// Its zero value maps finite points to the origin.
type Affine struct {
	A, B, C float64
	D, E, F float64
}

// Apply transforms p according to the affine coefficients using float64 arithmetic.
// The result can be non-finite even when p and the coefficients are finite.
func (a Affine) Apply(p Point) Point {
	return Point{
		X: a.A*p.X + a.B*p.Y + a.C,
		Y: a.D*p.X + a.E*p.Y + a.F,
	}
}

// IsFinite reports whether all six coefficients are finite.
func (a Affine) IsFinite() bool {
	return isFinite(a.A) &&
		isFinite(a.B) &&
		isFinite(a.C) &&
		isFinite(a.D) &&
		isFinite(a.E) &&
		isFinite(a.F)
}
