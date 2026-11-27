package flame

import "testing"

func TestLookupVariation(t *testing.T) {
	point := Point{Y: 2}
	tests := []struct {
		name string
		want Point
	}{
		{name: "linear", want: Point{Y: 2}},
		{name: "sinusoidal", want: Point{Y: 0.9092974268256817}},
		{name: "spherical", want: Point{Y: 0.5}},
		{name: "swirl", want: Point{X: 1.3072872417272239, Y: -1.5136049906158564}},
		{name: "horseshoe", want: Point{X: -2}},
		{name: "polar", want: Point{Y: 1}},
		{name: "heart", want: Point{Y: -2}},
		{name: "disk", want: Point{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			apply, found := lookupVariation(tt.name)
			known := IsKnownVariation(tt.name)

			if !known {
				t.Errorf("IsKnownVariation(%q) = false, want true", tt.name)
			}
			if !found || apply == nil {
				t.Fatalf("lookupVariation(%q) did not return a function", tt.name)
			}

			got, ok := apply(point)

			if !ok {
				t.Fatalf("%s(%+v) = (%+v, false), want a valid point", tt.name, point, got)
			}
			assertPointNear(t, got, tt.want, 1e-12, 1e-12)
		})
	}
}

func TestLookupVariationRejectsUnknownNames(t *testing.T) {
	for _, name := range []string{"spiral", "Linear", "linear ", " linear", ""} {
		apply, found := lookupVariation(name)
		known := IsKnownVariation(name)

		if found || apply != nil {
			t.Errorf("lookupVariation(%q) returned non-nil function = %t and found = %t, want both false", name, apply != nil, found)
		}
		if known {
			t.Errorf("IsKnownVariation(%q) = true, want false", name)
		}
	}
}
