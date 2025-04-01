// Package spandrel checks the spandrel walls that hold the fill in over the ring. The
// fill pushes each wall outward, the more so under traffic, and a wall that turns over
// or slides on the ring's back is the commonest way an old arch bridge comes to need
// work. Each section of wall along the span is checked as a gravity wall, per metre of
// its length, with the fill's push from Rankine's active pressure.
package spandrel

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/units"
)

// ErrSpandrel is wrapped by every error from a wall that cannot be checked.
var ErrSpandrel = errors.New("spandrel")

// Wall is a spandrel wall and the fill behind it.
type Wall struct {
	Thickness  float64 // m
	UnitWeight float64 // of the wall's masonry, kN/m3
	Fill       float64 // unit weight of the fill, kN/m3
	Friction   float64 // the fill's angle of internal friction, degrees
	// Surcharge is the pressure of traffic on the road behind the wall, kPa.
	Surcharge float64
	// Base is the coefficient of friction between the wall and the ring's back.
	Base float64
}

// Active is Rankine's coefficient of active earth pressure.
func Active(friction float64) float64 {
	s := math.Sin(units.Radians(friction))
	return (1 - s) / (1 + s)
}

// Section is the wall checked at one height.
type Section struct {
	X, Height float64
	// Push of the fill and traffic on the wall, kN/m, and its height above the base.
	Push, Lever float64
	Overturning float64 // restoring over overturning moment
	Sliding     float64 // friction over push
}

// Check checks the wall where it stands `height` above the ring's back, at x along the
// span.
func (w Wall) Check(x, height float64) (Section, error) {
	switch {
	case !(w.Thickness > 0) || !(w.UnitWeight > 0) || w.Fill < 0 || w.Surcharge < 0 || w.Base <= 0:
		return Section{}, fmt.Errorf("%w: wall thickness, weight and base friction above nought", ErrSpandrel)
	case w.Friction < 0 || w.Friction >= 90:
		return Section{}, fmt.Errorf("%w: a fill friction of %g degrees", ErrSpandrel, w.Friction)
	case height < 0:
		return Section{}, fmt.Errorf("%w: a wall %g m high", ErrSpandrel, height)
	}
	ka := Active(w.Friction)
	soil := ka * w.Fill * height * height / 2
	traffic := ka * w.Surcharge * height
	push := soil + traffic
	s := Section{X: x, Height: height, Push: push, Overturning: math.Inf(1), Sliding: math.Inf(1)}
	if push == 0 {
		return s, nil
	}
	s.Lever = (soil*height/3 + traffic*height/2) / push
	weight := w.UnitWeight * w.Thickness * height
	s.Overturning = weight * w.Thickness / 2 / (push * s.Lever)
	s.Sliding = w.Base * weight / push
	return s, nil
}

// Along checks the wall at each point of a span where the ring's back lies at the given
// heights below the road.
func (w Wall) Along(xs, depths []float64) ([]Section, error) {
	if len(xs) != len(depths) {
		return nil, fmt.Errorf("%w: %d places and %d depths", ErrSpandrel, len(xs), len(depths))
	}
	out := make([]Section, len(xs))
	for i := range xs {
		s, err := w.Check(xs[i], depths[i])
		if err != nil {
			return nil, err
		}
		out[i] = s
	}
	return out, nil
}

// Worst is the section with the least margin against overturning.
func Worst(ss []Section) Section {
	worst := Section{Overturning: math.Inf(1)}
	for _, s := range ss {
		if s.Overturning < worst.Overturning {
			worst = s
		}
	}
	return worst
}
