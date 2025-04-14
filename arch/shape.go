// Package arch describes the shape of an arch ring: the curve of its intrados, the soffit
// a centering is built to, from the left springing to the right, and the ring of masonry
// laid on it to a given thickness.
//
// Each shape is a curve of a parameter t from 0 at the left springing to 1 at the right,
// with the crown at t = 1/2 for every symmetrical shape here.
package arch

import (
	"errors"
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/springline/geom"
)

// ErrShape is wrapped by every error from an arch that cannot be drawn.
var ErrShape = errors.New("arch shape")

// Shape is the intrados of an arch.
type Shape struct {
	Kind string
	Span float64
	Rise float64
	// Radius of the arcs, for the shapes drawn from centres.
	Radius float64
	// Pointed is true when the crown is a corner, where two arcs meet.
	Pointed bool
	// Haunch is the radius of the haunch arcs of a three centred arch.
	Haunch float64
	point  func(t float64) geom.Point
	// table of arc length against t, for dividing the ring
	ts, ls []float64
}

func shapeErr(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrShape, fmt.Sprintf(format, a...))
}

func checkSpan(span, rise float64) error {
	if !(span > 0) || math.IsInf(span, 0) {
		return shapeErr("the span must be above nought, not %g", span)
	}
	if !(rise > 0) || math.IsInf(rise, 0) {
		return shapeErr("the rise must be above nought, not %g", rise)
	}
	return nil
}

func newShape(kind string, span, rise, radius float64, point func(float64) geom.Point) *Shape {
	s := &Shape{Kind: kind, Span: span, Rise: rise, Radius: radius, point: point}
	const n = 4000
	s.ts = make([]float64, n+1)
	s.ls = make([]float64, n+1)
	prev := point(0)
	for i := 1; i <= n; i++ {
		t := float64(i) / n
		p := point(t)
		s.ts[i] = t
		s.ls[i] = s.ls[i-1] + geom.Dist(prev, p)
		prev = p
	}
	return s
}

// Segmental is an arc of a circle less than a half circle, given by its span and rise.
func Segmental(span, rise float64) (*Shape, error) {
	if err := checkSpan(span, rise); err != nil {
		return nil, err
	}
	if rise > span/2+1e-9 {
		return nil, shapeErr("a segmental arch rises at most half its span; %g over %g is a horseshoe", rise, span)
	}
	r := (span*span/4 + rise*rise) / (2 * rise)
	cy := rise - r
	half := math.Asin(math.Min(1, span/(2*r)))
	kind := "segmental"
	if math.Abs(rise-span/2) < 1e-9 {
		kind = "semicircular"
	}
	return newShape(kind, span, rise, r, func(t float64) geom.Point {
		a := -half + 2*half*t // angle from the vertical, left negative
		return geom.P(span/2+r*math.Sin(a), cy+r*math.Cos(a))
	}), nil
}

// Semicircular is a half circle on the springing line.
func Semicircular(span float64) (*Shape, error) { return Segmental(span, span/2) }

// Pointed is a two centred arch: each side an arc of `radius` struck from a centre on the
// springing line. A radius equal to the span is the equilateral Gothic arch; a radius of
// half the span is a semicircle.
func Pointed(span, radius float64) (*Shape, error) {
	if !(span > 0) {
		return nil, shapeErr("the span must be above nought, not %g", span)
	}
	if radius < span/2-1e-9 {
		return nil, shapeErr("a pointed arch needs a radius of at least half the span, not %g", radius)
	}
	rise := math.Sqrt(radius*radius - (radius-span/2)*(radius-span/2))
	// the angle the crown makes at the right arc's centre, and at the left one's from pi
	top := math.Acos(math.Max(-1, math.Min(1, (radius-span/2)/radius)))
	s := newShape("pointed", span, rise, radius, func(t float64) geom.Point {
		if t <= 0.5 {
			a := math.Pi - top*(2*t) // left arc, centre (radius, 0), from its springing at pi
			return geom.P(radius+radius*math.Cos(a), radius*math.Sin(a))
		}
		a := top * (2 - 2*t) // right arc, centre (span - radius, 0), down to its springing at 0
		return geom.P(span-radius+radius*math.Cos(a), radius*math.Sin(a))
	})
	s.Pointed = radius > span/2+1e-9
	return s, nil
}

// Elliptical is a half ellipse with the span as its major axis.
func Elliptical(span, rise float64) (*Shape, error) {
	if err := checkSpan(span, rise); err != nil {
		return nil, err
	}
	return newShape("elliptical", span, rise, 0, func(t float64) geom.Point {
		a := math.Pi * (1 - t)
		return geom.P(span/2+span/2*math.Cos(a), rise*math.Sin(a))
	}), nil
}

// Parabolic is the parabola through both springings and the crown.
func Parabolic(span, rise float64) (*Shape, error) {
	if err := checkSpan(span, rise); err != nil {
		return nil, err
	}
	return newShape("parabolic", span, rise, 0, func(t float64) geom.Point {
		x := span * t
		return geom.P(x, 4*rise*x*(span-x)/(span*span))
	}), nil
}

// Catenary is the hanging chain turned over, the line of thrust of the ring's own weight
// when the ring is thin and of even section.
func Catenary(span, rise float64) (*Shape, error) {
	if err := checkSpan(span, rise); err != nil {
		return nil, err
	}
	// solve rise = a (cosh(span / 2a) - 1) for the parameter a by bisection on log a
	f := func(a float64) float64 { return a*(math.Cosh(span/(2*a))-1) - rise }
	lo, hi := span/1000, span*1000
	for i := 0; i < 200; i++ {
		mid := math.Sqrt(lo * hi)
		if f(mid) > 0 {
			lo = mid
		} else {
			hi = mid
		}
	}
	a := math.Sqrt(lo * hi)
	return newShape("catenary", span, rise, a, func(t float64) geom.Point {
		x := span * t
		return geom.P(x, rise-a*(math.Cosh((x-span/2)/a)-1))
	}), nil
}

// Point is the intrados at t.
func (s *Shape) Point(t float64) geom.Point { return s.point(t) }

// Tangent is the unit direction of the intrados at t, running from left to right. At the
// corner of a pointed crown it is the bisector of the two sides, so the crown joint is
// upright.
func (s *Shape) Tangent(t float64) geom.Point {
	const h = 1e-6
	if s.Pointed && math.Abs(t-0.5) < h {
		left := s.point(0.5).Sub(s.point(0.5 - h)).Unit()
		right := s.point(0.5 + h).Sub(s.point(0.5)).Unit()
		return left.Add(right).Unit()
	}
	a, b := math.Max(0, t-h), math.Min(1, t+h)
	if s.Pointed && t < 0.5 {
		b = math.Min(b, 0.5)
	} else if s.Pointed && t > 0.5 {
		a = math.Max(a, 0.5)
	}
	return s.point(b).Sub(s.point(a)).Unit()
}

// Normal is the unit normal at t pointing out of the soffit into the ring.
func (s *Shape) Normal(t float64) geom.Point { return s.Tangent(t).Perp() }

// Length is the length of the intrados from springing to springing.
func (s *Shape) Length() float64 { return s.ls[len(s.ls)-1] }

// AtLength is the parameter t a distance l along the intrados from the left springing.
func (s *Shape) AtLength(l float64) float64 {
	if l <= 0 {
		return 0
	}
	if l >= s.Length() {
		return 1
	}
	i := sort.SearchFloat64s(s.ls, l)
	f := (l - s.ls[i-1]) / (s.ls[i] - s.ls[i-1])
	return s.ts[i-1] + f*(s.ts[i]-s.ts[i-1])
}

// Extrados is the back of a ring of the given thickness, measured along the normal.
func (s *Shape) Extrados(t, thickness float64) geom.Point {
	return s.Point(t).Add(s.Normal(t).Scale(thickness))
}

// HeightAt is the height of the intrados above the springing at a distance x along the
// span, and false outside the span.
func (s *Shape) HeightAt(x float64) (float64, bool) {
	if x < 0 || x > s.Span {
		return 0, false
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if s.point(mid).X < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return s.point((lo + hi) / 2).Y, true
}

// ThreeCentred is a basket handle arch: a flat crown arc meeting two sharper haunch
// arcs, each struck through `haunch` degrees from a centre on the springing line, the
// arcs touching where they meet. It is drawn to a given span and rise, the haunch radius
// and the crown radius following from them.
func ThreeCentred(span, rise, haunch float64) (*Shape, error) {
	if err := checkSpan(span, rise); err != nil {
		return nil, err
	}
	if haunch <= 0 || haunch >= 90 {
		return nil, shapeErr("the haunch arcs turn through more than 0 and less than 90 degrees, not %g", haunch)
	}
	a := haunch * math.Pi / 180
	sa, ca := math.Sin(a), math.Cos(a)
	// the haunch radius r1 and crown radius r2 meet both the half span and the rise:
	//   r1 (1 - cos a) + r2 cos a = span / 2
	//   r1 sin a + r2 (1 - sin a) = rise
	r1 := (rise - (1-sa)*span/(2*ca)) / (sa - (1-sa)*(1-ca)/ca)
	r2 := (span/2 - r1*(1-ca)) / ca
	if !(r1 > 0) || r2 < r1 || rise >= span/2 {
		return nil, shapeErr("a rise of %g on a %g span cannot be drawn with %g degree haunches", rise, span, haunch)
	}
	crownY := rise - r2
	lh, lc := r1*a, r2*(math.Pi-2*a)
	edge := lh / (2*lh + lc) // the share of t each haunch takes
	s := newShape("three-centred", span, rise, r2, func(t float64) geom.Point {
		switch {
		case t <= edge:
			th := math.Pi - a*t/edge
			return geom.P(r1+r1*math.Cos(th), r1*math.Sin(th))
		case t >= 1-edge:
			th := a * (1 - t) / edge
			return geom.P(span-r1+r1*math.Cos(th), r1*math.Sin(th))
		}
		th := math.Pi - a - (math.Pi-2*a)*(t-edge)/(1-2*edge)
		return geom.P(span/2+r2*math.Cos(th), crownY+r2*math.Sin(th))
	})
	s.Haunch = r1
	return s, nil
}
