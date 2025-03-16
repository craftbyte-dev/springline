// Package abutment checks the abutment an arch springs from: that the arch's thrust
// does not overturn it about its toe or slide it on its base, and that the ground under
// it is not overloaded. Everything is per metre width of the barrel.
//
// The abutment is a block of masonry in elevation, wider at its base than at its top if
// it is battered, with the arch springing from its top on the side facing the span. The
// thrust pushes it away from the span; the arch's reaction and its own weight hold it.
package abutment

import (
	"errors"
	"fmt"
	"math"
)

// ErrAbutment is wrapped by every error from an abutment that cannot be checked.
var ErrAbutment = errors.New("abutment")

// Abutment is the block the arch springs from, measured from the face toward the span.
type Abutment struct {
	Height float64 // m from the base to the springing
	Base   float64 // m, width at the base
	Top    float64 // m, width at the springing; the face is upright and the back battered
	// UnitWeight of the masonry, kN/m3.
	UnitWeight float64
	// Friction is the coefficient of friction between the base and the ground.
	Friction float64
	// Bearing is the pressure the ground may take, kPa.
	Bearing float64
	// Backing is the extra weight bearing on the back of the abutment, such as the fill
	// over it, kN per metre, acting at the middle of the top.
	Backing float64
}

// Check is the abutment's stability under one springing's forces.
type Check struct {
	Overturning float64 // restoring over overturning moment about the toe
	Sliding     float64 // friction over thrust
	// Eccentricity of the resultant on the base from its middle, toward the toe, m.
	Eccentricity float64
	MiddleThird  bool
	// Pressure is the peak pressure under the base, kPa.
	Pressure float64
	Weight   float64 // of the abutment and its backing, kN/m
}

// Stability checks the abutment under a horizontal thrust h pushing it away from the
// span and a vertical reaction v pressing down, both acting at the springing.
func (a Abutment) Stability(h, v float64) (Check, error) {
	switch {
	case !(a.Height > 0) || !(a.Base > 0) || !(a.Top > 0) || a.Top > a.Base:
		return Check{}, fmt.Errorf("%w: height and widths must be above nought, the top no wider than the base", ErrAbutment)
	case !(a.UnitWeight > 0) || a.Friction <= 0 || a.Bearing <= 0 || a.Backing < 0:
		return Check{}, fmt.Errorf("%w: weight, friction and bearing must be above nought", ErrAbutment)
	case h < 0 || v < 0:
		return Check{}, fmt.Errorf("%w: a thrust of %g and reaction of %g", ErrAbutment, h, v)
	}
	// x is measured from the face under the springing, toward the back; the toe is at
	// the back's foot, x = Base, which the thrust turns the abutment about
	rect := a.Top * a.Height * a.UnitWeight
	tri := (a.Base - a.Top) * a.Height / 2 * a.UnitWeight
	xRect := a.Top / 2
	xTri := a.Top + (a.Base-a.Top)/3
	weight := rect + tri + a.Backing
	vertical := weight + v
	// moments about the toe; the springing reaction acts at the face, x = 0
	restoring := rect*(a.Base-xRect) + tri*(a.Base-xTri) + a.Backing*(a.Base-a.Top/2) + v*a.Base
	overturning := h * a.Height
	c := Check{Weight: weight}
	c.Overturning = math.Inf(1)
	if overturning > 0 {
		c.Overturning = restoring / overturning
	}
	c.Sliding = math.Inf(1)
	if h > 0 {
		c.Sliding = a.Friction * vertical / h
	}
	// where the resultant meets the base, from the toe
	fromToe := (restoring - overturning) / vertical
	c.Eccentricity = a.Base/2 - fromToe
	c.MiddleThird = math.Abs(c.Eccentricity) <= a.Base/6+1e-12
	switch {
	case fromToe <= 0:
		c.Pressure = math.Inf(1)
	case c.MiddleThird:
		c.Pressure = vertical / a.Base * (1 + 6*math.Abs(c.Eccentricity)/a.Base)
	default:
		near := math.Min(fromToe, a.Base-fromToe)
		c.Pressure = 2 * vertical / (3 * near)
	}
	return c, nil
}

// Safe is true when the abutment passes with the given margins: at least `overturn` on
// overturning, `slide` on sliding, and the bearing pressure within the ground's limit.
func (c Check) Safe(a Abutment, overturn, slide float64) bool {
	return c.Overturning >= overturn && c.Sliding >= slide && c.Pressure <= a.Bearing
}
