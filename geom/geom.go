// Package geom is plane geometry in the elevation of an arch: x along the span from the
// left springing, y up from the springing line, both in metres.
package geom

import "math"

// Point is a position in the elevation, or a vector between two.
type Point struct{ X, Y float64 }

// P makes a point.
func P(x, y float64) Point { return Point{x, y} }

// Add returns p + q.
func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

// Sub returns p - q.
func (p Point) Sub(q Point) Point { return Point{p.X - q.X, p.Y - q.Y} }

// Scale returns k p.
func (p Point) Scale(k float64) Point { return Point{k * p.X, k * p.Y} }

// Dot is the dot product.
func (p Point) Dot(q Point) float64 { return p.X*q.X + p.Y*q.Y }

// Cross is the z part of the cross product, positive when q is anticlockwise of p.
func (p Point) Cross(q Point) float64 { return p.X*q.Y - p.Y*q.X }

// Len is the length of p as a vector.
func (p Point) Len() float64 { return math.Hypot(p.X, p.Y) }

// Unit is p scaled to length one; the zero vector stays zero.
func (p Point) Unit() Point {
	l := p.Len()
	if l == 0 {
		return p
	}
	return p.Scale(1 / l)
}

// Perp is p turned a quarter turn anticlockwise.
func (p Point) Perp() Point { return Point{-p.Y, p.X} }

// Dist is the distance between two points.
func Dist(p, q Point) float64 { return q.Sub(p).Len() }

// Lerp is the point a fraction t of the way from p to q.
func Lerp(p, q Point, t float64) Point { return p.Add(q.Sub(p).Scale(t)) }

// Polygon is a closed polygon by its corners in order.
type Polygon []Point

// Area is the signed area, positive when the corners run anticlockwise.
func (g Polygon) Area() float64 {
	a := 0.0
	for i := range g {
		j := (i + 1) % len(g)
		a += g[i].Cross(g[j])
	}
	return a / 2
}

// Centroid is the centre of area. A polygon of no area gives the mean of its corners.
func (g Polygon) Centroid() Point {
	a := g.Area()
	if math.Abs(a) < 1e-15 {
		var s Point
		for _, p := range g {
			s = s.Add(p)
		}
		if len(g) == 0 {
			return s
		}
		return s.Scale(1 / float64(len(g)))
	}
	var cx, cy float64
	for i := range g {
		j := (i + 1) % len(g)
		f := g[i].Cross(g[j])
		cx += (g[i].X + g[j].X) * f
		cy += (g[i].Y + g[j].Y) * f
	}
	return Point{cx / (6 * a), cy / (6 * a)}
}

// PolylineLength is the length along a run of points.
func PolylineLength(ps []Point) float64 {
	l := 0.0
	for i := 1; i < len(ps); i++ {
		l += Dist(ps[i-1], ps[i])
	}
	return l
}

// LineIntersect is where the line through a and b meets the line through c and d, and
// false when they are parallel.
func LineIntersect(a, b, c, d Point) (Point, bool) {
	r := b.Sub(a)
	s := d.Sub(c)
	den := r.Cross(s)
	if math.Abs(den) < 1e-14*math.Max(1, r.Len()*s.Len()) {
		return Point{}, false
	}
	t := c.Sub(a).Cross(s) / den
	return a.Add(r.Scale(t)), true
}

// SegmentParam is where the line through a and b crosses the segment c to d, as a
// fraction along c to d, and false when it misses the segment or runs parallel to it.
func SegmentParam(a, b, c, d Point) (float64, bool) {
	r := b.Sub(a)
	s := d.Sub(c)
	den := r.Cross(s)
	if math.Abs(den) < 1e-14*math.Max(1, r.Len()*s.Len()) {
		return 0, false
	}
	u := c.Sub(a).Cross(r) / den
	return u, u >= -1e-12 && u <= 1+1e-12
}

// DistToSegment is the distance from p to the segment a to b.
func DistToSegment(p, a, b Point) float64 {
	ab := b.Sub(a)
	l2 := ab.Dot(ab)
	if l2 == 0 {
		return Dist(p, a)
	}
	t := math.Max(0, math.Min(1, p.Sub(a).Dot(ab)/l2))
	return Dist(p, a.Add(ab.Scale(t)))
}

// Rotate turns p about the origin by rad radians anticlockwise.
func Rotate(p Point, rad float64) Point {
	s, c := math.Sincos(rad)
	return Point{c*p.X - s*p.Y, s*p.X + c*p.Y}
}
