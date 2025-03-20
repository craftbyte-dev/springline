// Package centering works out what the timber centering carries while the ring is built
// on it, before the key goes in and the ring can stand alone.
//
// Each voussoir is laid on the one below. Where its lower bed slopes at less than the
// angle of friction it stays put of itself; steeper, it would slide off its bed toward
// the soffit, and the centering must push it back up its bed with
//
//	P = W (sin b - tan f cos b)
//
// where W is its weight, b the slope of its lower bed from the horizontal and f the angle
// of friction on the bed, with no help from the mortar, which is still wet.
package centering

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/units"
)

// ErrCentering is wrapped by every error from a centering that cannot be worked out.
var ErrCentering = errors.New("centering")

// Piece is one voussoir's load on the centering, per metre width of the barrel.
type Piece struct {
	Index int
	// Slope of the voussoir's lower bed from the horizontal, degrees.
	Slope float64
	// Weight of the voussoir and Load on the centering, kN/m.
	Weight, Load float64
	// Vertical part of the load, which the centering's supports take.
	Vertical float64
}

// Loads works out each voussoir's load on the centering, laid from both springings.
func Loads(r arch.Ring, pieces []arch.Voussoir, friction float64) ([]Piece, error) {
	if friction < 0 || friction >= 90 {
		return nil, fmt.Errorf("%w: an angle of friction of %g degrees", ErrCentering, friction)
	}
	mu := math.Tan(units.Radians(friction))
	out := make([]Piece, len(pieces))
	for i, v := range pieces {
		// the lower bed is the joint nearer the springing it was laid from
		t := v.T0
		if v.T0+v.T1 > 1 {
			t = v.T1
		}
		in, outer := r.Joint(t)
		dir := outer.Sub(in).Unit() // along the bed, out from the soffit
		slope := math.Abs(units.DegreesOf(math.Atan2(dir.Y, math.Abs(dir.X))))
		w := v.Area * r.UnitWeight
		b := units.Radians(slope)
		load := w * (math.Sin(b) - mu*math.Cos(b))
		if load < 1e-5*w {
			load = 0 // a level bed with no friction is on the point of sliding, not sliding
		}
		// the centering pushes up the bed, so its vertical part is load times the bed's rise
		out[i] = Piece{Index: i, Slope: slope, Weight: w, Load: load, Vertical: load * math.Abs(dir.Y)}
	}
	return out, nil
}

// Summary is the whole load on the centering.
type Summary struct {
	Weight   float64 // of the ring, kN/m
	Load     float64 // on the centering, kN/m
	Vertical float64 // taken by its supports, kN/m
	// Free is how many voussoirs at each springing stand without the centering.
	Free int
}

// Sum adds up the pieces.
func Sum(ps []Piece) Summary {
	var s Summary
	for i, p := range ps {
		s.Weight += p.Weight
		s.Load += p.Load
		s.Vertical += p.Vertical
		if p.Load == 0 && i < (len(ps)+1)/2 {
			s.Free++
		}
	}
	return s
}

// PerRib is the vertical load one rib of the centering carries when ribs stand at the
// given spacing across the barrel, kN.
func PerRib(s Summary, spacing float64) float64 { return s.Vertical * spacing }
