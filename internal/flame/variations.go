package flame

import "math"

// Variation formulas are based on The Fractal Flame Algorithm
// by Scott Draves and Erik Reckase (2008).
// https://flam3.com/flame_draves.pdf
//
// Notation:
// r^2 = x^2 + y^2
// r = sqrt(r^2)
// theta = atan2(x, y), using the project's angular convention.

// linear returns the input point unchanged.
func linear(p Point) (Point, bool) {
	return p, true
}

// sinusoidal maps each coordinate through sin, producing a point in [-1, 1]^2.
func sinusoidal(p Point) (Point, bool) {
	return Point{X: math.Sin(p.X), Y: math.Sin(p.Y)}, true
}

// spherical applies radial inversion (x/r^2, y/r^2).
// It is undefined at the origin.
func spherical(p Point) (Point, bool) {
	scale := max(math.Abs(p.X), math.Abs(p.Y))
	if scale == 0 {
		return Point{}, false
	}

	// Scale before squaring to keep the denominator in [1, 2].
	u, v := p.X/scale, p.Y/scale
	d := u*u + v*v

	return Point{X: (u / d) / scale, Y: (v / d) / scale}, true
}

// swirl rotates the point by pi/2 - r^2, preserving its radius.
func swirl(p Point) (Point, bool) {
	radiusSquared := p.X*p.X + p.Y*p.Y
	if !isFinite(radiusSquared) {
		return Point{}, false
	}

	sin, cos := math.Sincos(radiusSquared)
	return Point{
		X: p.X*sin - p.Y*cos,
		Y: p.X*cos + p.Y*sin,
	}, true
}

// horseshoe maps (x, y) to ((x^2-y^2)/r, 2*x*y/r).
// At the origin, it returns (0, 0) by continuous extension.
func horseshoe(p Point) (Point, bool) {
	scale := max(math.Abs(p.X), math.Abs(p.Y))
	if scale == 0 {
		return Point{}, true
	}

	u, v := p.X/scale, p.Y/scale
	radius := math.Hypot(u, v)

	// Use the smaller coordinate at its original scale to avoid underflow during normalization.
	var y float64
	if math.Abs(p.X) >= math.Abs(p.Y) {
		y = (2 * u / radius) * p.Y
	} else {
		y = (2 * v / radius) * p.X
	}

	return Point{
		X: scale * ((u - v) * (u + v) / radius),
		Y: y,
	}, true
}

// polar maps (x, y) to (theta/pi, r-1).
// It is undefined at the origin because the angle is undefined.
func polar(p Point) (Point, bool) {
	radius := math.Hypot(p.X, p.Y)
	if radius == 0 {
		return Point{}, false
	}

	return Point{X: flameAngle(p) / math.Pi, Y: radius - 1}, true
}

// heart maps (x, y) to (r*sin(theta*r), -r*cos(theta*r)).
// At the origin, it returns (0, 0) by continuous extension.
func heart(p Point) (Point, bool) {
	radius := math.Hypot(p.X, p.Y)
	if !isFinite(radius) {
		return Point{}, false
	}
	if radius == 0 {
		return Point{}, true
	}

	phase := flameAngle(p) * radius
	if !isFinite(phase) {
		return Point{}, false
	}

	sin, cos := math.Sincos(phase)
	return Point{X: radius * sin, Y: -radius * cos}, true
}

// disk maps (x, y) to ((theta/pi)*sin(pi*r), (theta/pi)*cos(pi*r)).
// It is undefined at the origin because the angle is undefined.
func disk(p Point) (Point, bool) {
	radius := math.Hypot(p.X, p.Y)
	if radius == 0 || !isFinite(radius) {
		return Point{}, false
	}

	phase := math.Pi * radius
	if !isFinite(phase) {
		return Point{}, false
	}

	angle := flameAngle(p) / math.Pi
	sin, cos := math.Sincos(phase)
	return Point{X: angle * sin, Y: angle * cos}, true
}

// flameAngle measures the angle from the positive Y axis toward the positive X axis.
func flameAngle(p Point) float64 {
	if p.X == 0 {
		// Use +Pi on the negative Y axis for either sign of zero in X.
		p.X = 0
	}

	return math.Atan2(p.X, p.Y)
}
