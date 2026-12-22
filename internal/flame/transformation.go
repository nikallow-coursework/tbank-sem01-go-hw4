package flame

import (
	"errors"
	"fmt"
)

// Transformation applies an affine map followed by one variation.
// Its zero value rejects all points.
type Transformation struct {
	affine Affine
	apply  variation
}

// NewTransformation validates the affine coefficients and resolves the variation by name.
func NewTransformation(affine Affine, name string) (*Transformation, error) {
	if !affine.IsFinite() {
		return nil, errors.New("affine coefficients must be finite")
	}

	apply, ok := lookupVariation(name)
	if !ok {
		return nil, fmt.Errorf("unknown variation %q", name)
	}

	return &Transformation{affine: affine, apply: apply}, nil
}

// Apply returns the transformed finite point, or Point{} and false for
// an uninitialized transformation or an invalid point at any stage.
func (t *Transformation) Apply(p Point) (Point, bool) {
	if t == nil || t.apply == nil || !p.IsFinite() {
		return Point{}, false
	}

	q := t.affine.Apply(p)
	if !q.IsFinite() {
		return Point{}, false
	}

	result, ok := t.apply(q)
	if !ok || !result.IsFinite() {
		return Point{}, false
	}

	return result, true
}
