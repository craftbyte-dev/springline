// Package bricks sets out a brick ring: rings of half a brick each, the bricks on edge
// round the arch with their length across the barrel, a collar joint between rings, and
// bed joints that taper, thin at the soffit and wider at the back. When the joints at the
// back of a ring open too wide the ring needs bricks cut to a taper, or more rings.
package bricks

import (
	"errors"
	"fmt"
	"math"
	"strings"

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

// Mix is a mortar of one binder and sand, by volume.
type Mix struct {
	Name string
	// Sand is the parts of sand to each part of binder.
	Sand float64
	// Density of the binder as it comes in the bag, kg/m3.
	Density float64
}

// Mixes are the mortars a brick arch is usually laid in: natural hydraulic limes for
// old work and repairs, and a cement lime mortar.
var Mixes = []Mix{
	{"nhl 2", 3, 600},
	{"nhl 3.5", 2.5, 700},
	{"nhl 5", 2, 800},
	{"cement lime", 3, 1000},
}

// LookupMix finds a mortar by name, ignoring case.
func LookupMix(name string) (Mix, error) {
	for _, m := range Mixes {
		if strings.EqualFold(m.Name, strings.TrimSpace(name)) {
			return m, nil
		}
	}
	names := make([]string, len(Mixes))
	for i, m := range Mixes {
		names[i] = m.Name
	}
	return Mix{}, fmt.Errorf("%w: no mortar %q; known: %s", ErrBricks, name, strings.Join(names, ", "))
}

// Bulking is how much more dry material a cubic metre of mortar takes: the binder fills
// the spaces in the sand, so the dry parts add up to more than the mortar they make.
const Bulking = 1.3

// SandDensity is the weight of damp building sand, kg/m3.
const SandDensity = 1600

// BagWeight is the weight of one bag of binder, kg.
const BagWeight = 25

// Materials is what a volume of mortar takes to make: the binder in kg and in bags, and
// the sand in kg.
func (m Mix) Materials(volume float64) (binder float64, bags int, sand float64) {
	if !(volume > 0) {
		return 0, 0, 0
	}
	dry := volume * Bulking
	binderVolume := dry / (1 + m.Sand)
	binder = binderVolume * m.Density
	sand = (dry - binderVolume) * SandDensity
	return binder, int(math.Ceil(binder/BagWeight - 1e-9)), sand
}

// Order is how many bricks to buy for a ring that takes n, allowing a fraction more for
// breakage and cutting, rounded up to whole packs.
func Order(n int, waste float64, pack int) int {
	if n <= 0 {
		return 0
	}
	want := int(math.Ceil(float64(n)*(1+math.Max(0, waste)) - 1e-9))
	if pack <= 1 {
		return want
	}
	return (want + pack - 1) / pack * pack
}
