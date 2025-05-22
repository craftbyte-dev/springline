package geom_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func samePoint(p, q geom.Point) bool { return testkit.Close(p.X, q.X) && testkit.Close(p.Y, q.Y) }

func TestVectors(t *testing.T) {
	p, q := geom.P(3, 4), geom.P(1, -2)
	if p.Add(q) != geom.P(4, 2) || p.Sub(q) != geom.P(2, 6) || p.Scale(2) != geom.P(6, 8) {
		t.Error("add, sub or scale")
	}
	if p.Dot(q) != -5 || p.Cross(q) != -10 || p.Len() != 5 {
		t.Error("dot, cross or length")
	}
	if !samePoint(p.Unit(), geom.P(0.6, 0.8)) || geom.P(0, 0).Unit() != geom.P(0, 0) || p.Perp() != geom.P(-4, 3) {
		t.Error("unit or perp")
	}
	if geom.Dist(p, q) != math.Hypot(2, 6) || geom.Lerp(p, q, 0.5) != geom.P(2, 1) {
		t.Error("dist or lerp")
	}
	if !samePoint(geom.Rotate(geom.P(1, 0), math.Pi/2), geom.P(0, 1)) {
		t.Error("rotate")
	}
}

func TestPolygons(t *testing.T) {
	square := geom.Polygon{geom.P(0, 0), geom.P(2, 0), geom.P(2, 2), geom.P(0, 2)}
	if square.Area() != 4 || !samePoint(square.Centroid(), geom.P(1, 1)) {
		t.Errorf("square: %v %v", square.Area(), square.Centroid())
	}
	clockwise := geom.Polygon{geom.P(0, 0), geom.P(0, 2), geom.P(2, 2), geom.P(2, 0)}
	if clockwise.Area() != -4 || !samePoint(clockwise.Centroid(), geom.P(1, 1)) {
		t.Error("a clockwise polygon has negative area and the same centroid")
	}
	tri := geom.Polygon{geom.P(0, 0), geom.P(3, 0), geom.P(0, 3)}
	if !samePoint(tri.Centroid(), geom.P(1, 1)) {
		t.Errorf("triangle centroid %v", tri.Centroid())
	}
	flat := geom.Polygon{geom.P(0, 0), geom.P(1, 0), geom.P(2, 0)}
	if !samePoint(flat.Centroid(), geom.P(1, 0)) || !samePoint(geom.Polygon{}.Centroid(), geom.P(0, 0)) {
		t.Error("a polygon of no area")
	}
	if geom.PolylineLength([]geom.Point{geom.P(0, 0), geom.P(3, 4), geom.P(3, 10)}) != 11 {
		t.Error("polyline length")
	}
}

func TestIntersections(t *testing.T) {
	x, ok := geom.LineIntersect(geom.P(0, 0), geom.P(2, 2), geom.P(0, 2), geom.P(2, 0))
	if !ok || !samePoint(x, geom.P(1, 1)) {
		t.Errorf("diagonals %v %v", x, ok)
	}
	if _, ok := geom.LineIntersect(geom.P(0, 0), geom.P(1, 0), geom.P(0, 1), geom.P(1, 1)); ok {
		t.Error("parallel lines meet")
	}
	u, ok := geom.SegmentParam(geom.P(0, 1), geom.P(5, 1), geom.P(2, 0), geom.P(2, 4))
	if !ok || !testkit.Close(u, 0.25) {
		t.Errorf("crossing at %v %v", u, ok)
	}
	if u, ok := geom.SegmentParam(geom.P(0, 5), geom.P(5, 5), geom.P(2, 0), geom.P(2, 4)); ok || !testkit.Close(u, 1.25) {
		t.Errorf("a line past the end of the segment: %v %v", u, ok)
	}
	if _, ok := geom.SegmentParam(geom.P(0, 0), geom.P(0, 1), geom.P(1, 0), geom.P(1, 4)); ok {
		t.Error("parallel line crosses a segment")
	}
	if geom.DistToSegment(geom.P(1, 3), geom.P(0, 0), geom.P(2, 0)) != 3 ||
		geom.DistToSegment(geom.P(5, 4), geom.P(0, 0), geom.P(2, 0)) != 5 ||
		geom.DistToSegment(geom.P(3, 4), geom.P(0, 0), geom.P(0, 0)) != 5 {
		t.Error("distance to a segment")
	}
}
