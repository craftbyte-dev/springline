// Package bricks sets out a brick ring: rings of half a brick each, the bricks on edge
// round the arch with their length across the barrel, a collar joint between rings, and
// bed joints that taper, thin at the soffit and wider at the back. When the joints at the
// back of a ring open too wide the ring needs bricks cut to a taper, or more rings.
package bricks

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/arch"
)

// ErrBricks is wrapped by every error from a brick ring that cannot be set out.
var ErrBricks = errors.New("bricks")

// Brick is the size of a brick, m.
type Brick struct {
	Length, Width, Height float64
}

// Standard is the common metric brick, 215 x 102.5 x 65 mm.
var Standard = Brick{0.215, 0.1025, 0.065}

// Course is one half-brick ring.
type Course struct {
	Ring int
	// Inner and Outer are the radii of the ring's soffit and back, measured as the
	// distance out from the arch's intrados along the normal.
	Inner, Outer float64
	// Bricks round the ring, and the bed joint at its soffit and its back, m.
	Bricks      int
	SoffitJoint float64
	BackJoint   float64
	TooWide     bool
}

// Setting is what the courses are laid to.
type Setting struct {
	Brick Brick
	// Joint is the thinnest bed joint, at the soffit of each ring, and Collar the joint
	// between rings; MaxJoint the widest bed joint allowed at the back of a ring.
	Joint, Collar, MaxJoint float64
}

// Default is a ring of standard bricks with 3 mm joints at the soffit rising to no more
// than 15 mm at the back, and 10 mm collar joints.
var Default = Setting{Brick: Standard, Joint: 0.003, Collar: 0.01, MaxJoint: 0.015}

// lengthAt is the length of the curve lying `out` from the intrados, along the normal.
func lengthAt(s *arch.Shape, out float64) float64 {
	const n = 2000
	total := 0.0
	prev := s.Extrados(0, out)
	for i := 1; i <= n; i++ {
		p := s.Extrados(float64(i)/n, out)
		total += math.Hypot(p.X-prev.X, p.Y-prev.Y)
		prev = p
	}
	return total
}

// SetOut lays the ring's thickness in half-brick rings, as many as fit.
func SetOut(r arch.Ring, s Setting) ([]Course, error) {
	b := s.Brick
	if !(b.Length > 0 && b.Width > 0 && b.Height > 0) || s.Joint < 0 || s.Collar < 0 || s.MaxJoint < s.Joint {
		return nil, fmt.Errorf("%w: a brick of %+v with joints %g, %g and %g", ErrBricks, b, s.Joint, s.Collar, s.MaxJoint)
	}
	rings := int(math.Floor((r.Thickness + s.Collar + 1e-9) / (b.Width + s.Collar)))
	if rings < 1 {
		return nil, fmt.Errorf("%w: a ring %g m thick holds no half-brick ring of %g m", ErrBricks, r.Thickness, b.Width)
	}
	out := make([]Course, rings)
	for k := 0; k < rings; k++ {
		inner := float64(k) * (b.Width + s.Collar)
		outer := inner + b.Width
		soffit := lengthAt(r.Shape, inner)
		back := lengthAt(r.Shape, outer)
		n := int(math.Floor(soffit / (b.Height + s.Joint)))
		if n < 1 {
			n = 1
		}
		// n bricks with n joints between them and at the ends
		sj := soffit/float64(n) - b.Height
		bj := back/float64(n) - b.Height
		out[k] = Course{Ring: k + 1, Inner: inner, Outer: outer, Bricks: n, SoffitJoint: sj, BackJoint: bj, TooWide: bj > s.MaxJoint+1e-12}
	}
	return out, nil
}

// Count is the bricks in the whole ring across a barrel of the given width, and the
// mortar in it, m3.
func Count(r arch.Ring, cs []Course, s Setting) (bricks int, mortar float64) {
	across := int(math.Ceil(r.Width / (s.Brick.Length + s.Joint)))
	for _, c := range cs {
		bricks += c.Bricks * across
	}
	brickVolume := float64(bricks) * s.Brick.Length * s.Brick.Width * s.Brick.Height
	return bricks, math.Max(0, r.Area()*r.Width-brickVolume)
}
