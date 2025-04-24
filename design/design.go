// Package design sizes a new ring: the thinnest that carries a vehicle with the factor of
// safety wanted, found by halving the range of thicknesses tried, and Rankine's old rule
// of thumb for the thickness at the crown to set beside it.
package design

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/loads"
)

// ErrDesign is wrapped by every error from a ring that cannot be sized.
var ErrDesign = errors.New("design")

// Rankine is his rule for the crown of a single arch, the square root of 0.12 times the
// radius in feet, written here in metres.
func Rankine(radius float64) float64 {
	if radius <= 0 {
		return 0
	}
	const ft = 0.3048
	return ft * math.Sqrt(0.12*radius/ft)
}

// Factor is how a ring of a given thickness fares: its collapse factor.
type Factor func(b loads.Bridge) (float64, error)

// Thinnest finds the thinnest ring, to within `tol` metres, whose factor reaches `want`,
// between lo and hi. The road stays at the same level, so a thinner ring has deeper fill
// over it.
func Thinnest(b loads.Bridge, want, lo, hi, tol float64, factor Factor) (float64, float64, error) {
	if !(lo > 0) || !(hi > lo) || !(tol > 0) {
		return 0, 0, fmt.Errorf("%w: thicknesses from %g to %g to within %g", ErrDesign, lo, hi, tol)
	}
	road := b.RoadLevel()
	at := func(t float64) (float64, error) {
		trial := b
		trial.Ring.Thickness = t
		trial.FillAtCrown = road - b.Ring.Shape.Rise - t
		if trial.FillAtCrown < 0 {
			return 0, fmt.Errorf("%w: a ring of %g m stands above the road", ErrDesign, t)
		}
		return factor(trial)
	}
	top, err := at(hi)
	if err != nil {
		return 0, 0, err
	}
	if top < want {
		return 0, 0, fmt.Errorf("%w: even %g m reaches only %.2f of %.2f", ErrDesign, hi, top, want)
	}
	if f, err := at(lo); err == nil && f >= want {
		return lo, f, nil
	}
	got := top
	for hi-lo > tol {
		mid := (lo + hi) / 2
		f, err := at(mid)
		if err == nil && f >= want {
			hi, got = mid, f
		} else {
			lo = mid
		}
	}
	return hi, got, nil
}

// RoundUp rounds a thickness up to the next multiple of a step, such as 25 mm or a
// brick's ring.
func RoundUp(t, step float64) float64 {
	if step <= 0 {
		return t
	}
	// clean off the last bits a product of decimals leaves, so 18 x 0.025 is 0.45
	return math.Round(math.Ceil(t/step-1e-9)*step*1e9) / 1e9
}
