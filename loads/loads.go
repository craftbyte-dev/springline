// Package loads works out what bears on each voussoir of the ring, per metre width of the
// barrel: the voussoir's own weight, the column of fill and road above it, and wheel
// loads spread down through the fill.
//
// Loads act vertically, so for the thrust line only their size and their line of action
// matter; the point given is where the line of action meets the voussoir.
package loads

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
)

// ErrLoad is wrapped by every error from a load case that cannot be worked out.
var ErrLoad = errors.New("load")

// Load is a vertical force on one voussoir, in kN per metre width, acting down the line
// x = X.
type Load struct {
	X, V float64
}

// Bridge is the ring with what lies above it.
type Bridge struct {
	Ring arch.Ring
	// Voussoirs is how many pieces the ring is analysed in.
	Voussoirs int
	// FillAtCrown is the depth of fill and surfacing over the extrados at the crown, m.
	FillAtCrown float64
	// FillWeight of the fill, kN/m3.
	FillWeight float64
	// Surfacing thickness in m, part of FillAtCrown, and its unit weight in kN/m3.
	Surfacing       float64
	SurfacingWeight float64
	// Dispersal is the angle from the vertical a wheel load spreads at through the fill,
	// and SurfacingDispersal the angle through the road above it; nought means the same.
	Dispersal          float64
	SurfacingDispersal float64
	// Backing is the height above the springings to which the haunches are filled with
	// solid masonry, weighing BackingWeight in kN/m3, instead of loose fill.
	Backing       float64
	BackingWeight float64
	// Share is the part of the fill and the traffic this ring carries: one for a ring
	// that is whole, less for one of several rings that have come apart.
	Share float64
}

// share is the part of the loads over the ring that it carries, one when not set.
func (b Bridge) share() float64 {
	if b.Share == 0 {
		return 1
	}
	return b.Share
}

// Separated is the innermost of n rings that have parted, each of a part of the
// thickness and carrying a part of the fill and traffic, with what lies above all n of
// them still above it: the ring that fails first when rings come apart.
func (b Bridge) Separated(n int) (Bridge, error) {
	if n < 1 {
		return Bridge{}, fmt.Errorf("%w: %d rings", ErrLoad, n)
	}
	out := b
	out.Ring.Thickness = b.Ring.Thickness / float64(n)
	// the outer rings are taken at the fill's weight, a little light for brick, and with
	// the fill they sit on the inner ring with its share
	out.FillAtCrown = b.FillAtCrown + b.Ring.Thickness - out.Ring.Thickness
	out.Share = b.share() / float64(n)
	return out, nil
}

// Saddle is the bridge strengthened with a slab of concrete cast over the back of the
// ring, `depth` thick, in place of as much of the fill: the road stays where it was. The
// saddle is taken to act with the ring as one, so the ring is that much thicker, at a
// unit weight between the masonry's and the concrete's in the proportion of each.
func (b Bridge) Saddle(depth, unitWeight float64) (Bridge, error) {
	switch {
	case !(depth > 0) || math.IsInf(depth, 0):
		return Bridge{}, fmt.Errorf("%w: a saddle %g m thick", ErrLoad, depth)
	case !(unitWeight > 0) || math.IsInf(unitWeight, 0):
		return Bridge{}, fmt.Errorf("%w: a saddle of %g kN/m3", ErrLoad, unitWeight)
	case depth > b.FillAtCrown-b.Surfacing+1e-12:
		return Bridge{}, fmt.Errorf("%w: a saddle %g m thick does not fit in the %g m of fill under the road at the crown",
			ErrLoad, depth, b.FillAtCrown-b.Surfacing)
	}
	out := b
	t := b.Ring.Thickness
	out.Ring.Thickness = t + depth
	out.Ring.UnitWeight = (t*b.Ring.UnitWeight + depth*unitWeight) / (t + depth)
	out.FillAtCrown = b.FillAtCrown - depth
	return out, nil
}

// Check refuses a bridge whose loads cannot be worked out.
func (b Bridge) Check() error {
	switch {
	case b.Voussoirs < 3:
		return fmt.Errorf("%w: analyse the ring in three or more voussoirs, not %d", ErrLoad, b.Voussoirs)
	case b.FillAtCrown < 0:
		return fmt.Errorf("%w: the fill at the crown cannot be %g m deep", ErrLoad, b.FillAtCrown)
	case b.Surfacing < 0 || b.Surfacing > b.FillAtCrown:
		return fmt.Errorf("%w: the surfacing of %g m must lie within the %g m over the crown", ErrLoad, b.Surfacing, b.FillAtCrown)
	case b.Backing < 0 || b.BackingWeight < 0 || (b.Backing > 0 && b.BackingWeight == 0):
		return fmt.Errorf("%w: backing to %g m must have a weight, not %g kN/m3", ErrLoad, b.Backing, b.BackingWeight)
	case b.FillWeight < 0 || b.SurfacingWeight < 0:
		return fmt.Errorf("%w: fill and surfacing cannot weigh less than nothing", ErrLoad)
	case b.Share < 0 || b.Share > 1:
		return fmt.Errorf("%w: a ring cannot carry %g of the load", ErrLoad, b.Share)
	case b.SurfacingDispersal < 0 || b.SurfacingDispersal >= 80:
		return fmt.Errorf("%w: a dispersal through the road of %g degrees", ErrLoad, b.SurfacingDispersal)
	case b.Dispersal < 0 || b.Dispersal >= 80:
		return fmt.Errorf("%w: a dispersal of %g degrees from the vertical", ErrLoad, b.Dispersal)
	}
	return nil
}

// Shallow is the depth of fill over the crown under which a wheel bears on the ring
// almost as a point, m: below this the road over the crown wants looking at, whatever
// the analysis says, as the ring takes every pass of every wheel.
const Shallow = 0.3

// Warnings are the things about the fill over a ring that an analysis takes on trust and
// an engineer should look at on site. None of them stops the analysis.
func (b Bridge) Warnings() []string {
	var out []string
	crownBack := b.Ring.Shape.Rise + b.Ring.Thickness
	switch {
	case b.FillAtCrown == 0:
		out = append(out, "the road is laid straight on the ring with no fill over the crown")
	case b.FillAtCrown < Shallow:
		out = append(out, fmt.Sprintf("only %.0f mm of fill over the crown, under %.0f mm: a wheel bears almost straight on the ring",
			b.FillAtCrown*1000, Shallow*1000))
	case b.FillAtCrown > b.Ring.Shape.Rise:
		out = append(out, fmt.Sprintf("%.2f m of fill over the crown is more than the %.2f m the arch rises: the fill, not the traffic, loads the ring most",
			b.FillAtCrown, b.Ring.Shape.Rise))
	}
	if b.FillAtCrown > 0 && b.Surfacing == b.FillAtCrown {
		out = append(out, "the surfacing is the whole depth over the crown, with no fill beneath it")
	}
	if b.Backing > b.RoadLevel() {
		out = append(out, fmt.Sprintf("the backing, %.2f m above the springings, stands above the road at %.2f m", b.Backing, b.RoadLevel()))
	} else if b.Backing > crownBack {
		out = append(out, fmt.Sprintf("the backing, %.2f m above the springings, rises over the back of the crown at %.2f m: it is a solid spandrel", b.Backing, crownBack))
	}
	return out
}

// RoadLevel is the height of the road above the springing line.
func (b Bridge) RoadLevel() float64 {
	s := b.Ring.Shape
	return s.Rise + b.Ring.Thickness + b.FillAtCrown
}

// Pieces are the voussoirs the ring is analysed in.
func (b Bridge) Pieces() []arch.Voussoir { return b.Ring.Voussoirs(b.Voussoirs) }

// backX is the span of the extrados of one voussoir along x.
func (b Bridge) backX(v arch.Voussoir) (float64, float64) {
	x0, x1 := v.Corners[3].X, v.Corners[2].X
	if x0 > x1 {
		x0, x1 = x1, x0
	}
	return x0, x1
}

// extradosHeight is the height of the ring's back above x, found along the voussoir.
func (b Bridge) extradosHeight(v arch.Voussoir, x float64) float64 {
	lo, hi := v.T0, v.T1
	r := b.Ring
	f := func(t float64) float64 { return r.Shape.Extrados(t, r.Thickness).X - x }
	if f(lo) > f(hi) {
		lo, hi = hi, lo
	}
	for i := 0; i < 60; i++ {
		mid := (lo + hi) / 2
		if f(mid) < 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	return r.Shape.Extrados((lo+hi)/2, r.Thickness).Y
}

// Dead is each voussoir's own weight together with the fill and road above its back,
// per metre width, acting through their common centre of gravity.
func (b Bridge) Dead() ([]Load, error) {
	if err := b.Check(); err != nil {
		return nil, err
	}
	road := b.RoadLevel()
	out := make([]Load, 0, b.Voussoirs)
	for _, v := range b.Pieces() {
		self := v.Area * b.Ring.UnitWeight
		x0, x1 := b.backX(v)
		const steps = 24
		var fill, moment float64
		for k := 0; k < steps; k++ {
			x := x0 + (x1-x0)*(float64(k)+0.5)/steps
			back := b.extradosHeight(v, x)
			depth := math.Max(0, road-back)
			surf := math.Min(depth, b.Surfacing)
			// below the backing's level the haunch is solid masonry, above it fill
			solid := math.Max(0, math.Min(b.Backing, road-surf)-back)
			loose := depth - surf - solid
			w := (loose*b.FillWeight + solid*b.BackingWeight + surf*b.SurfacingWeight) * (x1 - x0) / steps * b.share()
			fill += w
			moment += w * x
		}
		total := self + fill
		x := v.Centroid.X
		if total > 0 {
			x = (self*v.Centroid.X + moment) / total
		}
		out = append(out, Load{X: x, V: total})
	}
	return out, nil
}

// Axle is a wheel line across the bridge: its position along the span and its load.
type Axle struct {
	X    float64 // m from the left springing
	Load float64 // kN for the whole axle
}

// Contact is the length of road a tyre bears on, m.
const Contact = 0.3

// Live spreads the axles through the fill onto the voussoirs below them, per metre width
// of a strip `effective` metres wide that is taken to carry the whole axle.
func (b Bridge) Live(axles []Axle, effective float64) ([]Load, error) {
	if err := b.Check(); err != nil {
		return nil, err
	}
	if !(effective > 0) {
		return nil, fmt.Errorf("%w: an effective width of %g m", ErrLoad, effective)
	}
	pieces := b.Pieces()
	out := make([]Load, len(pieces))
	for i, v := range pieces {
		out[i].X = v.Centroid.X
	}
	road := b.RoadLevel()
	for _, a := range axles {
		if a.X < 0 || a.X > b.Ring.Shape.Span {
			return nil, fmt.Errorf("%w: an axle at %g m is off the span", ErrLoad, a.X)
		}
		// the depth of cover under the wheel decides how far the load spreads
		mid := pieces[len(pieces)/2]
		for _, v := range pieces {
			if x0, x1 := b.backX(v); a.X >= x0 && a.X <= x1 {
				mid = v
				break
			}
		}
		depth := math.Max(0, road-b.extradosHeight(mid, a.X))
		half := Contact/2 + b.Spread(depth)
		lo, hi := a.X-half, a.X+half
		per := a.Load / effective / (hi - lo) * b.share()
		for i, v := range pieces {
			x0, x1 := b.backX(v)
			l, h := math.Max(lo, x0), math.Min(hi, x1)
			if h <= l {
				continue
			}
			w := per * (h - l)
			// move the line of action to the middle of the share this voussoir takes
			c := (l + h) / 2
			if out[i].V+w > 0 {
				out[i].X = (out[i].X*out[i].V + c*w) / (out[i].V + w)
			}
			out[i].V += w
		}
	}
	return out, nil
}

// Spread is how far a wheel load spreads to each side on its way down `depth` metres of
// road and fill: at the road's own angle through the surfacing, when one is given, then
// at the fill's angle below it.
func (b Bridge) Spread(depth float64) float64 {
	if depth <= 0 {
		return 0
	}
	road := math.Min(depth, b.Surfacing)
	angle := b.Dispersal
	if b.SurfacingDispersal > 0 {
		angle = b.SurfacingDispersal
	}
	tan := func(deg float64) float64 { return math.Tan(deg * math.Pi / 180) }
	return road*tan(angle) + (depth-road)*tan(b.Dispersal)
}

// Scale is a set of loads each multiplied by a factor, along the same lines.
func Scale(ls []Load, factor float64) []Load {
	out := make([]Load, len(ls))
	for i, l := range ls {
		out[i] = Load{X: l.X, V: l.V * factor}
	}
	return out
}

// Add combines two sets of loads on the same voussoirs, the second scaled by `factor`.
func Add(a, b []Load, factor float64) []Load {
	out := make([]Load, len(a))
	for i := range a {
		v := a[i].V + factor*b[i].V
		x := a[i].X
		if v > 0 {
			x = (a[i].X*a[i].V + factor*b[i].X*b[i].V) / v
		}
		out[i] = Load{X: x, V: v}
	}
	return out
}

// Total is the sum of the loads.
func Total(ls []Load) float64 {
	s := 0.0
	for _, l := range ls {
		s += l.V
	}
	return s
}

// Point is where the axle stands on a road at the given level.
func (a Axle) Point(road float64) geom.Point { return geom.P(a.X, road) }
