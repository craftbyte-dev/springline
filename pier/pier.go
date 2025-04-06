// Package pier checks the pier between two spans of a viaduct. The spans either side
// lean on it; their thrusts cancel while both carry the same, but a load on one span
// pushes harder on that side and the pier must take the difference. Everything is per
// metre width of the barrel.
package pier

import (
	"errors"
	"fmt"
	"math"
)

// ErrPier is wrapped by every error from a pier that cannot be checked.
var ErrPier = errors.New("pier")

// Pier is a rectangular block between two springings, one on each edge of its top.
type Pier struct {
	Height, Width float64 // m
	UnitWeight    float64 // kN/m3
	Friction      float64
	Bearing       float64 // kPa the ground may take
}

// Side is what one span puts on the pier: its horizontal thrust and vertical reaction.
type Side struct{ H, V float64 }

// Check is the pier's stability.
type Check struct {
	// Net is the out of balance thrust, toward the side with the smaller thrust.
	Net         float64
	Vertical    float64
	Overturning float64 // restoring over overturning moment about the toe
	Sliding     float64
	Pressure    float64 // peak under the base, kPa
	MiddleThird bool
}

// Stability checks the pier under the spans on its left and right.
func (p Pier) Stability(left, right Side) (Check, error) {
	if !(p.Height > 0) || !(p.Width > 0) || !(p.UnitWeight > 0) || p.Friction <= 0 || p.Bearing <= 0 {
		return Check{}, fmt.Errorf("%w: height, width, weight, friction and bearing above nought", ErrPier)
	}
	if left.H < 0 || right.H < 0 || left.V < 0 || right.V < 0 {
		return Check{}, fmt.Errorf("%w: a span pulling on the pier", ErrPier)
	}
	// the pier turns about the foot of the side the net thrust pushes toward; the
	// reaction of the span on that side stands right over the toe and has no lever,
	// the other one stands the whole width away
	net := math.Abs(left.H - right.H)
	far := left.V
	if right.H > left.H {
		far = right.V
	}
	weight := p.Height * p.Width * p.UnitWeight
	vertical := weight + left.V + right.V
	restoring := weight*p.Width/2 + far*p.Width
	c := Check{Net: net, Vertical: vertical, Overturning: math.Inf(1), Sliding: math.Inf(1)}
	if net > 0 {
		c.Overturning = restoring / (net * p.Height)
		c.Sliding = p.Friction * vertical / net
	}
	fromToe := (restoring - net*p.Height) / vertical
	e := p.Width/2 - fromToe
	c.MiddleThird = math.Abs(e) <= p.Width/6+1e-12
	switch {
	case fromToe <= 0:
		c.Pressure = math.Inf(1)
	case c.MiddleThird:
		c.Pressure = vertical / p.Width * (1 + 6*math.Abs(e)/p.Width)
	default:
		c.Pressure = 2 * vertical / (3 * math.Min(fromToe, p.Width-fromToe))
	}
	return c, nil
}

// Safe is true when the pier passes with the given margins.
func (c Check) Safe(p Pier, overturn, slide float64) bool {
	return c.Overturning >= overturn && c.Sliding >= slide && c.Pressure <= p.Bearing
}
