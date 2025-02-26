// Package mexe is the old military method of assessing a masonry arch bridge: a
// provisional axle load from the span and the depth of ring and fill at the crown, cut
// down by factors for the arch's shape, its materials, its joints and its condition.
//
// The method is empirical and known to be conservative for short spans and generous for
// some long ones; it is a first look, to be followed by a thrust line or mechanism
// analysis. The factor tables here follow the published charts as closely as a table of
// a few points can, and should be checked against the charts for a real assessment.
package mexe

import (
	"errors"
	"fmt"
	"math"
)

// ErrMexe is wrapped by every error from an assessment that cannot be made.
var ErrMexe = errors.New("mexe")

// Cap is the most the provisional axle load may be, in tonnes.
const Cap = 70.0

// Arch is what the method needs to know of the bridge.
type Arch struct {
	Span        float64 // m, clear span at the springings
	RiseCrown   float64 // m, rise of the intrados at the crown
	RiseQuarter float64 // m, rise of the intrados at the quarter points
	Ring        float64 // m, ring thickness at the crown
	Fill        float64 // m, depth from the road to the extrados at the crown
	// Barrel is the factor for the ring's masonry, from 1.5 for granite to 1.0 for
	// sandstone or poor brick; FillFactor that of the fill, 1.0 for concrete down to 0.5
	// for weak or waterlogged fill.
	Barrel, FillFactor float64
	Joints             Joints
	// Condition is the engineer's factor for cracks and distortion, from 0 to 1.
	Condition float64
}

// Joints describes the mortar joints of the ring.
type Joints struct {
	Width    float64 // m, typical width of a bed joint
	Pointing float64 // m, depth the mortar is lost to from the face
	Mortar   string  // "good", "fair" or "poor"
}

// Result is the assessment and each factor that went into it.
type Result struct {
	Provisional float64 // tonnes, before the factors
	SpanRise    float64
	Profile     float64
	Material    float64
	Joint       float64
	Condition   float64
	// Modified is the allowable axle load in tonnes.
	Modified float64
}

// Provisional is the provisional axle load in tonnes: 740 (d + h)^2 / L^1.3, no more
// than the cap.
func Provisional(span, ring, fill float64) float64 {
	return math.Min(Cap, 740*math.Pow(ring+fill, 2)/math.Pow(span, 1.3))
}

// SpanRiseFactor is 1 for an arch rising a quarter of its span or more, falling for
// flatter arches, read from the chart between span over rise of 4 and 10.
func SpanRiseFactor(span, rise float64) float64 {
	ratio := span / rise
	table := [][2]float64{{4, 1}, {5, 0.93}, {6, 0.86}, {7, 0.8}, {8, 0.74}, {9, 0.69}, {10, 0.64}}
	if ratio <= table[0][0] {
		return 1
	}
	for i := 1; i < len(table); i++ {
		if ratio <= table[i][0] {
			a, b := table[i-1], table[i]
			return a[1] + (b[1]-a[1])*(ratio-a[0])/(b[0]-a[0])
		}
	}
	return table[len(table)-1][1]
}

// ProfileFactor rewards a ring that rises steeply from its springings: 2.3 ((rc - rq) /
// rc)^0.6, no more than 1, where a segmental arch has rq = 0.75 rc and scores 1.
func ProfileFactor(riseCrown, riseQuarter float64) float64 {
	gap := (riseCrown - riseQuarter) / riseCrown
	if gap <= 0 {
		return 0
	}
	return math.Min(1, 2.3*math.Pow(gap, 0.6))
}

// MaterialFactor weighs the barrel and fill factors by the depths of ring and fill.
func MaterialFactor(barrel, fillFactor, ring, fill float64) float64 {
	return (barrel*ring + fillFactor*fill) / (ring + fill)
}

// JointFactor is the product of the factors for joint width, lost pointing and mortar.
func JointFactor(j Joints) (float64, error) {
	var width float64
	switch {
	case j.Width <= 0.006:
		width = 1
	case j.Width <= 0.0125:
		width = 0.9
	default:
		width = 0.8
	}
	var depth float64
	switch {
	case j.Pointing <= 0:
		depth = 1
	case j.Pointing <= 0.0125:
		depth = 0.9
	case j.Pointing <= 0.025:
		depth = 0.8
	default:
		depth = 0.7
	}
	mortar := map[string]float64{"good": 1, "fair": 0.9, "poor": 0.7}[j.Mortar]
	if mortar == 0 {
		return 0, fmt.Errorf("%w: mortar is good, fair or poor, not %q", ErrMexe, j.Mortar)
	}
	return width * depth * mortar, nil
}

// Assess works the method through.
func Assess(a Arch) (Result, error) {
	switch {
	case !(a.Span > 0) || !(a.RiseCrown > 0) || !(a.Ring > 0):
		return Result{}, fmt.Errorf("%w: span, rise and ring must be above nought", ErrMexe)
	case a.Fill < 0 || a.RiseQuarter < 0 || a.RiseQuarter > a.RiseCrown:
		return Result{}, fmt.Errorf("%w: the fill is %g m and the quarter rise %g m of a %g m rise", ErrMexe, a.Fill, a.RiseQuarter, a.RiseCrown)
	case a.Barrel <= 0 || a.FillFactor <= 0 || a.Barrel > 1.5 || a.FillFactor > 1:
		return Result{}, fmt.Errorf("%w: barrel factor from 0 to 1.5 and fill factor to 1", ErrMexe)
	case a.Condition < 0 || a.Condition > 1:
		return Result{}, fmt.Errorf("%w: the condition factor runs from 0 to 1, not %g", ErrMexe, a.Condition)
	}
	fj, err := JointFactor(a.Joints)
	if err != nil {
		return Result{}, err
	}
	r := Result{
		Provisional: Provisional(a.Span, a.Ring, a.Fill),
		SpanRise:    SpanRiseFactor(a.Span, a.RiseCrown),
		Profile:     ProfileFactor(a.RiseCrown, a.RiseQuarter),
		Material:    MaterialFactor(a.Barrel, a.FillFactor, a.Ring, a.Fill),
		Joint:       fj,
		Condition:   a.Condition,
	}
	r.Modified = r.Provisional * r.SpanRise * r.Profile * r.Material * r.Joint * r.Condition
	return r, nil
}
