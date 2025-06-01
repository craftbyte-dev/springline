// Package templates gives the mason the shape of each voussoir to cut: the chords of its
// soffit and its back, the length of its beds, the angles at its corners, and the block
// of stone it must be won from. A symmetrical ring has each template twice, left and
// right, and the pairs are found so the mason cuts to one template for both.
package templates

import (
	"math"
	"sort"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/units"
)

// Template is the face of one voussoir in elevation.
type Template struct {
	Index int
	// Soffit and Back are the straight chords of the curved faces, m.
	Soffit, Back float64
	// Beds are the lengths of the lower and upper bed joints, m.
	Lower, Upper float64
	// Angle between the soffit chord and each bed, degrees: the bevel to set.
	LowerAngle, UpperAngle float64
	// Rise is the curve of the soffit off its chord, m: the template's sweep.
	Sweep float64
	// Block is the smallest rectangle the face fits in, square to the soffit chord.
	BlockLength, BlockHeight float64
	// Pair is the index of the voussoir cut to the same template, or the same index.
	Pair int
}

func angleBetween(a, b geom.Point) float64 {
	c := a.Unit().Dot(b.Unit())
	return units.DegreesOf(math.Acos(math.Max(-1, math.Min(1, c))))
}

// For makes a template for each voussoir.
func For(r arch.Ring, vs []arch.Voussoir) []Template {
	out := make([]Template, len(vs))
	for i, v := range vs {
		c := v.Corners // soffit at T0, soffit at T1, back at T1, back at T0
		chord := c[1].Sub(c[0])
		mid := r.Shape.Point((v.T0 + v.T1) / 2)
		// the sweep is how far the soffit's middle stands off its chord
		sweep := geom.DistToSegment(mid, c[0], c[1])
		// the block: project every corner onto the chord and its normal
		u := chord.Unit()
		n := u.Perp()
		minU, maxU, minN, maxN := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
		for _, p := range c {
			d := p.Sub(c[0])
			minU, maxU = math.Min(minU, d.Dot(u)), math.Max(maxU, d.Dot(u))
			minN, maxN = math.Min(minN, d.Dot(n)), math.Max(maxN, d.Dot(n))
		}
		out[i] = Template{
			Index:       i,
			Soffit:      chord.Len(),
			Back:        geom.Dist(c[3], c[2]),
			Lower:       geom.Dist(c[0], c[3]),
			Upper:       geom.Dist(c[1], c[2]),
			LowerAngle:  angleBetween(chord, c[3].Sub(c[0])),
			UpperAngle:  angleBetween(c[0].Sub(c[1]), c[2].Sub(c[1])),
			Sweep:       sweep,
			BlockLength: maxU - minU,
			BlockHeight: maxN - minN + sweep,
			Pair:        i,
		}
	}
	// a template and its mirror have their measures swapped end for end
	for i := range out {
		j := len(out) - 1 - i
		a, b := out[i], out[j]
		if near(a.Soffit, b.Soffit) && near(a.Back, b.Back) && near(a.Lower, b.Upper) && near(a.LowerAngle, b.UpperAngle) {
			out[i].Pair = j
		}
	}
	return out
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-6*math.Max(1, math.Abs(b)) }

// Distinct is how many templates the mason needs: one for each voussoir that has no
// twin, and one for each pair.
func Distinct(ts []Template) int {
	n := 0
	for _, t := range ts {
		if t.Pair >= t.Index {
			n++
		}
	}
	return n
}

// Stone is the volume of stone to win for each voussoir: its block times the length of
// the course across the barrel, m3.
func Stone(t Template, course float64) float64 { return t.BlockLength * t.BlockHeight * course }

// Lift is the weight of one dressed voussoir stone, kN: its face, a course long across
// the barrel, at the unit weight of the masonry. The rough block weighs more but is
// lifted at the banker, not on the centering.
func Lift(v arch.Voussoir, course, unitWeight float64) float64 {
	return v.Area * course * unitWeight
}

// Courses is how many stones lie side by side across a barrel of the given width, each a
// course long, and the length of the closing stone, which is cut short to fit. A barrel
// that takes whole courses closes on a full stone.
func Courses(width, course float64) (n int, last float64) {
	if !(width > 0) || !(course > 0) {
		return 0, 0
	}
	whole := math.Floor(width/course + 1e-9)
	rest := width - whole*course
	if rest < 1e-9 {
		return int(whole), course
	}
	return int(whole) + 1, rest
}

// Heavy lists the voussoirs whose stones weigh more than the lifting gear can take, kN,
// heaviest first; a twin is listed once, under the first of the pair.
func Heavy(ts []Template, vs []arch.Voussoir, course, unitWeight, limit float64) []int {
	var out []int
	for i, t := range ts {
		if t.Pair < t.Index {
			continue
		}
		if Lift(vs[i], course, unitWeight) > limit {
			out = append(out, i)
		}
	}
	sort.SliceStable(out, func(a, b int) bool {
		return Lift(vs[out[a]], course, unitWeight) > Lift(vs[out[b]], course, unitWeight)
	})
	return out
}
