package arch

import (
	"math"

	"github.com/craftbyte-dev/springline/geom"
)

// Ring is the masonry laid on an intrados: a ring of even thickness, measured square to
// the soffit, across the width of the barrel.
type Ring struct {
	Shape     *Shape
	Thickness float64 // m, square to the soffit
	Width     float64 // m, the barrel's width across the bridge
	// UnitWeight of the masonry in kN/m3.
	UnitWeight float64
}

// NewRing checks the ring is one that can be built.
func NewRing(s *Shape, thickness, width, unitWeight float64) (Ring, error) {
	switch {
	case !(thickness > 0):
		return Ring{}, shapeErr("the ring must be thicker than nought, not %g", thickness)
	case !(width > 0):
		return Ring{}, shapeErr("the barrel must be wider than nought, not %g", width)
	case !(unitWeight > 0):
		return Ring{}, shapeErr("the masonry must weigh something, not %g kN/m3", unitWeight)
	case s.Radius > 0 && s.Kind != "catenary" && thickness >= s.Span:
		return Ring{}, shapeErr("a ring %g m thick on a %g m span leaves no opening", thickness, s.Span)
	}
	return Ring{Shape: s, Thickness: thickness, Width: width, UnitWeight: unitWeight}, nil
}

// Joint is the bed joint at t: from the intrados out along the normal to the extrados.
func (r Ring) Joint(t float64) (inner, outer geom.Point) {
	inner = r.Shape.Point(t)
	return inner, r.Shape.Extrados(t, r.Thickness)
}

// Voussoir is one wedge of the ring between two joints.
type Voussoir struct {
	Index  int
	T0, T1 float64
	// Corners run intrados at T0, intrados at T1, extrados at T1, extrados at T0, with the
	// soffit and back drawn as straight chords.
	Corners  geom.Polygon
	Area     float64 // m2 in elevation
	Centroid geom.Point
	Weight   float64 // kN across the width of the barrel
}

// Voussoirs divides the ring into n voussoirs of equal length on the intrados. An odd
// number puts a keystone at the crown.
func (r Ring) Voussoirs(n int) []Voussoir {
	if n < 1 {
		n = 1
	}
	out := make([]Voussoir, n)
	length := r.Shape.Length()
	ts := make([]float64, n+1)
	for i := range ts {
		ts[i] = r.Shape.AtLength(length * float64(i) / float64(n))
	}
	ts[0], ts[n] = 0, 1
	for i := 0; i < n; i++ {
		out[i] = r.voussoir(i, ts[i], ts[i+1])
	}
	return out
}

// voussoir builds one wedge, following the curved soffit and back with a few points so
// its area and centroid are those of the true wedge, not of its chords.
func (r Ring) voussoir(i int, t0, t1 float64) Voussoir {
	const steps = 48
	var inner, outer []geom.Point
	for k := 0; k <= steps; k++ {
		t := t0 + (t1-t0)*float64(k)/steps
		a, b := r.Joint(t)
		inner = append(inner, a)
		outer = append(outer, b)
	}
	poly := make(geom.Polygon, 0, 2*steps+2)
	poly = append(poly, inner...)
	for k := len(outer) - 1; k >= 0; k-- {
		poly = append(poly, outer[k])
	}
	area := math.Abs(poly.Area())
	corners := geom.Polygon{inner[0], inner[steps], outer[steps], outer[0]}
	return Voussoir{
		Index:    i,
		T0:       t0,
		T1:       t1,
		Corners:  corners,
		Area:     area,
		Centroid: poly.Centroid(),
		Weight:   area * r.Width * r.UnitWeight,
	}
}

// Area is the area of the whole ring in elevation, in square metres.
func (r Ring) Area() float64 {
	total := 0.0
	for _, v := range r.Voussoirs(64) {
		total += v.Area
	}
	return total
}

// Weight is the weight of the whole ring across the barrel, in kN.
func (r Ring) Weight() float64 { return r.Area() * r.Width * r.UnitWeight }

// ThicknessRatio is the ring's thickness over its span, the first figure a builder
// looks at: about one in twenty for a road bridge of stone.
func (r Ring) ThicknessRatio() float64 { return r.Thickness / r.Shape.Span }
