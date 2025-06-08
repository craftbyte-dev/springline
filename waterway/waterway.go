// Package waterway measures the opening under an arch as the river sees it: the area of
// water that can pass at a given level, the width of the surface there, and how much
// air is left under the crown. Levels are taken above the river bed, with the springings
// standing a given height above it on upright abutment faces.
package waterway

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/arch"
)

// ErrWaterway is wrapped by every error from an opening that cannot be measured.
var ErrWaterway = errors.New("waterway")

// Opening is an arch over a river.
type Opening struct {
	Shape *arch.Shape
	// Springing is the height of the springings above the bed, m.
	Springing float64
}

// New is the opening under an arch whose springings stand `springing` metres above the bed.
func New(s *arch.Shape, springing float64) (Opening, error) {
	if s == nil {
		return Opening{}, fmt.Errorf("%w: no arch", ErrWaterway)
	}
	if !(springing >= 0) || math.IsInf(springing, 0) {
		return Opening{}, fmt.Errorf("%w: springings %g m above the bed", ErrWaterway, springing)
	}
	return Opening{Shape: s, Springing: springing}, nil
}

// Soffit is the height of the crown's soffit above the bed.
func (o Opening) Soffit() float64 { return o.Springing + o.Shape.Rise }

// samples along the intrados for the areas
const samples = 4000

// Area is the area of water passing under the arch at a level above the bed, m2: the
// upright sides below the springings and the arch above them, cut off at the surface.
func (o Opening) Area(level float64) float64 {
	if level <= 0 {
		return 0
	}
	s := o.Shape
	sides := s.Span * math.Min(level, o.Springing)
	cut := level - o.Springing
	if cut <= 0 {
		return sides
	}
	area := 0.0
	prev := s.Point(0)
	for i := 1; i <= samples; i++ {
		p := s.Point(float64(i) / samples)
		area += (p.X - prev.X) * (math.Min(p.Y, cut) + math.Min(prev.Y, cut)) / 2
		prev = p
	}
	return sides + area
}

// Full is the whole area under the arch down to the bed.
func (o Opening) Full() float64 { return o.Area(o.Soffit()) }

// Width is the width of the water surface at a level above the bed: the span below the
// springings, closing to nothing at the crown.
func (o Opening) Width(level float64) float64 {
	s := o.Shape
	h := level - o.Springing
	switch {
	case level < 0:
		return 0
	case h <= 0:
		return s.Span
	case h >= s.Rise:
		return 0
	}
	// find where the left half of the soffit passes the level
	lo, hi := 0.0, 0.5
	for i := 0; i < 80; i++ {
		mid := (lo + hi) / 2
		if s.Point(mid).Y < h {
			lo = mid
		} else {
			hi = mid
		}
	}
	return s.Span - 2*s.Point((lo+hi)/2).X
}

// Freeboard is the air left between a level and the soffit of the crown; below nought the
// arch is drowned and the river pushes on the ring.
func (o Opening) Freeboard(level float64) float64 { return o.Soffit() - level }

// Clear is the width of the opening a boat or a load of the given height above the
// surface can pass through, with the water at the level given.
func (o Opening) Clear(level, height float64) float64 { return o.Width(level + height) }
