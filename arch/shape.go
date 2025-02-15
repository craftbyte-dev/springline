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
	point   func(t float64) geom.Point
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
