// Package thrust finds lines of thrust in an arch ring: the funicular polygon of the loads
// on the voussoirs, which shows where the compression runs through each joint.
//
// A thrust line is fixed by three points it passes through. Through the left springing,
// the crown and the right springing it gives the horizontal thrust and the reactions; a
// line that stays inside the ring at every joint shows, by the safe theorem, that the
// arch can stand.
package thrust

import (
	"errors"
	"fmt"
	"math"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/loads"
)

// ErrThrust is wrapped by every error from a thrust line that cannot be drawn.
var ErrThrust = errors.New("thrust")

// Joint is one bed joint, from the intrados to the extrados.
type Joint struct {
	Inner, Outer geom.Point
}

// At is the point a fraction f of the way out across the joint, 0 at the soffit.
func (j Joint) At(f float64) geom.Point { return geom.Lerp(j.Inner, j.Outer, f) }

// Depth is the length of the joint.
func (j Joint) Depth() float64 { return geom.Dist(j.Inner, j.Outer) }

// Joints are the springing joints, every bed joint between voussoirs, in order from the
// left, and the crown section is given apart.
type Ring struct {
	Joints []Joint
	Crown  Joint
	Loads  []loads.Load
}

// FromBridge takes the joints of the bridge's voussoirs and the crown section.
func FromBridge(r arch.Ring, pieces []arch.Voussoir, ls []loads.Load) Ring {
	js := make([]Joint, 0, len(pieces)+1)
	for _, v := range pieces {
		a, b := r.Joint(v.T0)
		js = append(js, Joint{a, b})
	}
	a, b := r.Joint(1)
	js = append(js, Joint{a, b})
	ca, cb := r.Joint(0.5)
	return Ring{Joints: js, Crown: Joint{ca, cb}, Loads: ls}
}

// Crossing is where the thrust line passes through one joint.
type Crossing struct {
	Joint int
	At    geom.Point
	// Fraction of the way across the joint from the soffit: inside the ring from 0 to 1,
	// and in its middle third between 1/3 and 2/3.
	Fraction float64
	// Force is the thrust carried through the joint, kN per metre width.
	Force float64
	// Normal and Shear are its parts square to and along the joint.
	Normal, Shear float64
}

// Line is a line of thrust.
type Line struct {
	H, Left, Right float64 // horizontal thrust and the vertical reactions, kN per metre
	Points         []geom.Point
	Crossings      []Crossing
}

// Through finds the thrust line through points a fraction fa across the left springing
// joint, fc across the crown section and fb across the right springing joint.
//
// The loads are taken in voussoir order: the line through joint j carries the left
// reaction and the first j loads, whichever side of the springing point their lines of
// action fall, so the first voussoir's weight counts even when it hangs outside the
// point the line starts from.
func (r Ring) Through(fa, fc, fb float64) (Line, error) {
	n := len(r.Loads)
	if len(r.Joints) != n+1 || n == 0 {
		return Line{}, fmt.Errorf("%w: a ring needs a joint either side of each of its loads", ErrThrust)
	}
	a := r.Joints[0].At(fa)
	b := r.Joints[n].At(fb)
	c := r.Crown.At(fc)
	// moment about the vertical through x of the first k loads
	moment := func(k int, x float64) float64 {
		m := 0.0
		for _, l := range r.Loads[:k] {
			m += l.V * (x - l.X)
		}
		return m
	}
	left := 0 // loads wholly left of the crown section
	for left < n && r.Joints[left+1].At(0.5).X <= c.X+1e-12 {
		left++
	}
	// y(x) = ya + v (x - xa) - u M(x), with u = 1/H and v = VA/H
	m1, m2 := moment(left, c.X), moment(n, b.X)
	d1, d2 := c.X-a.X, b.X-a.X
	det := d1*(-m2) - d2*(-m1)
	if math.Abs(det) < 1e-12 {
		return Line{}, fmt.Errorf("%w: the three points do not fix a thrust line", ErrThrust)
	}
	r1, r2 := c.Y-a.Y, b.Y-a.Y
	v := (r1*(-m2) - r2*(-m1)) / det
	u := (d1*r2 - d2*r1) / det
	if u <= 0 {
		return Line{}, fmt.Errorf("%w: those points need the arch to pull, not push", ErrThrust)
	}
	h := 1 / u
	line := Line{H: h, Left: v * h, Right: loads.Total(r.Loads) - v*h}
	// a vertex of the polygon where each load's line of action is crossed
	line.Points = append(line.Points, a)
	for k, l := range r.Loads {
		line.Points = append(line.Points, geom.P(l.X, a.Y+v*(l.X-a.X)-u*moment(k, l.X)))
	}
	line.Points = append(line.Points, b)
	shear := line.Left
	for j, jt := range r.Joints {
		line.Crossings = append(line.Crossings, line.cross(j, jt, shear))
		if j < n {
			shear -= r.Loads[j].V
		}
	}
	return line, nil
}

// cross finds where the piece of the polygon carrying joint j's force meets the joint.
func (l Line) cross(j int, jt Joint, shear float64) Crossing {
	p, q := l.Points[j], l.Points[j+1]
	// a crossing beyond the joint's ends is kept, as a fraction below 0 or above 1; only
	// a piece of polygon running along the joint has no crossing at all
	f, ok := geom.SegmentParam(p, q, jt.Inner, jt.Outer)
	if !ok && f == 0 {
		f = math.NaN()
	}
	force := geom.P(l.H, shear) // along the line, its slope the shear over the thrust
	dir := jt.Outer.Sub(jt.Inner).Unit()
	normal := dir.Perp()
	return Crossing{
		Joint:    j,
		At:       jt.At(f),
		Fraction: f,
		Force:    force.Len(),
		Normal:   math.Abs(force.Dot(normal)),
		Shear:    math.Abs(force.Dot(dir)),
	}
}

// Inside is true when the line stays within the ring at every joint.
func (l Line) Inside() bool {
	for _, c := range l.Crossings {
		if !(c.Fraction >= -1e-9 && c.Fraction <= 1+1e-9) {
			return false
		}
	}
	return true
}

// Deviation is the farthest the line strays from the middle of a joint, as a fraction
// of half the joint: 1 is the edge of the ring.
func (l Line) Deviation() float64 {
	worst := 0.0
	for _, c := range l.Crossings {
		d := math.Abs(c.Fraction-0.5) * 2
		if math.IsNaN(d) {
			return math.Inf(1)
		}
		worst = math.Max(worst, d)
	}
	return worst
}

// Between finds the thrust line over part of the ring, from joint ia to joint ib, through
// points a fraction across joints ia, ic and ib. The loads on voussoirs before joint ia
// and after joint ib are carried by the ring outside and play no part. Its crossings are
// those of joints ia to ib, and Left and Right are the vertical forces at its two ends.
func (r Ring) Between(ia int, fa float64, ic int, fc float64, ib int, fb float64) (Line, error) {
	if !(0 <= ia && ia < ic && ic < ib && ib < len(r.Joints)) || len(r.Joints) != len(r.Loads)+1 {
		return Line{}, fmt.Errorf("%w: joints %d, %d and %d of %d are not in order", ErrThrust, ia, ic, ib, len(r.Joints))
	}
	a, c, b := r.Joints[ia].At(fa), r.Joints[ic].At(fc), r.Joints[ib].At(fb)
	moment := func(k int, x float64) float64 {
		m := 0.0
		for _, l := range r.Loads[ia:k] {
			m += l.V * (x - l.X)
		}
		return m
	}
	// the line through joint ic carries the loads ia to ic - 1; c is on that piece
	m1, m2 := moment(ic, c.X), moment(ib, b.X)
	d1, d2 := c.X-a.X, b.X-a.X
	det := d1*(-m2) - d2*(-m1)
	if math.Abs(det) < 1e-12 {
		return Line{}, fmt.Errorf("%w: the three points do not fix a thrust line", ErrThrust)
	}
	r1, r2 := c.Y-a.Y, b.Y-a.Y
	v := (r1*(-m2) - r2*(-m1)) / det
	u := (d1*r2 - d2*r1) / det
	if u <= 0 {
		return Line{}, fmt.Errorf("%w: those points need the arch to pull, not push", ErrThrust)
	}
	h := 1 / u
	line := Line{H: h, Left: v * h, Right: loads.Total(r.Loads[ia:ib]) - v*h}
	line.Points = append(line.Points, a)
	for k := ia; k < ib; k++ {
		l := r.Loads[k]
		line.Points = append(line.Points, geom.P(l.X, a.Y+v*(l.X-a.X)-u*moment(k, l.X)))
	}
	line.Points = append(line.Points, b)
	// the polygon here starts at joint ia, so shift the index for each piece
	shear := line.Left
	part := Line{H: h, Points: line.Points}
	for j := ia; j <= ib; j++ {
		c := part.cross(j-ia, r.Joints[j], shear)
		c.Joint = j
		line.Crossings = append(line.Crossings, c)
		if j < ib {
			shear -= r.Loads[j].V
		}
	}
	return line, nil
}
