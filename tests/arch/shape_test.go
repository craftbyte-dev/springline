package arch_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
)

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// must is for shapes the test knows are good; a bad one fails the test by panicking.
func must(s *arch.Shape, err error) *arch.Shape {
	if err != nil {
		panic(err)
	}
	return s
}

func TestEveryShapeSpansAndRises(t *testing.T) {
	shapes := map[string]*arch.Shape{}
	add := func(s *arch.Shape, err error) { s = must(s, err); shapes[s.Kind] = s }
	add(arch.Segmental(10, 2.5))
	add(arch.Semicircular(10))
	add(arch.Pointed(10, 10))
	add(arch.Elliptical(10, 3))
	add(arch.Parabolic(10, 3))
	add(arch.Catenary(10, 3))
	if len(shapes) != 6 {
		t.Fatalf("shapes %v", len(shapes))
	}
	for name, s := range shapes {
		if p := s.Point(0); !near(p.X, 0, 1e-9) || !near(p.Y, 0, 1e-9) {
			t.Errorf("%s: left springing at %v", name, p)
		}
		if p := s.Point(1); !near(p.X, s.Span, 1e-9) || !near(p.Y, 0, 1e-9) {
			t.Errorf("%s: right springing at %v", name, p)
		}
		if p := s.Point(0.5); !near(p.X, s.Span/2, 1e-9) || !near(p.Y, s.Rise, 1e-9) {
			t.Errorf("%s: crown at %v, rise %v", name, p, s.Rise)
		}
		if n := s.Normal(0.5); !near(n.X, 0, 1e-6) || !near(n.Y, 1, 1e-6) {
			t.Errorf("%s: the normal at the crown points %v", name, n)
		}
	}
}

func TestCircularArches(t *testing.T) {
	seg := must(arch.Segmental(10, 2.5))
	if seg.Kind != "segmental" || !near(seg.Radius, 6.25, 1e-12) {
		t.Errorf("segmental radius %v", seg.Radius)
	}
	semi := must(arch.Semicircular(8))
	if semi.Kind != "semicircular" || !near(semi.Length(), 4*math.Pi, 1e-5) {
		t.Errorf("semicircle length %v", semi.Length())
	}
	// every point of a circular intrados is a radius from the centre
	centre := geom.P(5, 2.5-6.25)
	for _, u := range []float64{0, 0.13, 0.5, 0.77, 1} {
		if d := geom.Dist(seg.Point(u), centre); !near(d, 6.25, 1e-9) {
			t.Errorf("t=%v is %v from the centre", u, d)
		}
	}
	// the springing normal of a semicircle points straight out sideways
	if n := semi.Normal(0); !near(n.X, -1, 1e-5) || !near(n.Y, 0, 1e-5) {
		t.Errorf("springing normal %v", n)
	}
}

func TestPointedArch(t *testing.T) {
	gothic := must(arch.Pointed(6, 6))
	if !near(gothic.Rise, 3*math.Sqrt(3), 1e-9) {
		t.Errorf("equilateral rise %v", gothic.Rise)
	}
	// the left side is struck from the right springing
	for _, u := range []float64{0.1, 0.3, 0.49} {
		if d := geom.Dist(gothic.Point(u), geom.P(6, 0)); !near(d, 6, 1e-9) {
			t.Errorf("left side t=%v is %v from its centre", u, d)
		}
	}
	// the crown is a point: the tangents either side meet at an angle
	l, r := gothic.Tangent(0.4999), gothic.Tangent(0.5001)
	if near(l.X, r.X, 1e-3) && near(l.Y, r.Y, 1e-3) {
		t.Error("a pointed crown has no single tangent")
	}
	if !gothic.Pointed {
		t.Error("a Gothic arch has a corner at its crown")
	}
	semi := must(arch.Pointed(6, 3))
	if !near(semi.Rise, 3, 1e-9) || semi.Pointed {
		t.Errorf("a pointed arch of half span radius is a semicircle, rise %v", semi.Rise)
	}
}

func TestCatenaryHangs(t *testing.T) {
	c := must(arch.Catenary(12, 4))
	if c.Radius <= 0 {
		t.Fatalf("catenary parameter %v", c.Radius)
	}
	// symmetrical, and higher than the parabola of the same rise at the quarter span
	p := must(arch.Parabolic(12, 4))
	cq, _ := c.HeightAt(3)
	pq, _ := p.HeightAt(3)
	// the catenary is the fuller curve: higher than the parabola at the quarter span
	if !near(pq, 3, 1e-9) || cq <= pq {
		t.Errorf("quarter span heights: catenary %v parabola %v", cq, pq)
	}
}

func TestLengthsAndHeights(t *testing.T) {
	semi := must(arch.Semicircular(10))
	if u := semi.AtLength(semi.Length() / 2); !near(u, 0.5, 1e-6) {
		t.Errorf("half way along is t=%v", u)
	}
	if semi.AtLength(-1) != 0 || semi.AtLength(1e9) != 1 {
		t.Error("lengths beyond the ends")
	}
	if h, ok := semi.HeightAt(5); !ok || !near(h, 5, 1e-6) {
		t.Errorf("height at the crown %v", h)
	}
	if h, ok := semi.HeightAt(1); !ok || !near(h, 3, 1e-6) {
		t.Errorf("height one metre in %v", h)
	}
	if _, ok := semi.HeightAt(11); ok {
		t.Error("height outside the span")
	}
	e := semi.Extrados(0.5, 0.6)
	if !near(e.Y, 5.6, 1e-6) {
		t.Errorf("extrados at the crown %v", e)
	}
}

func TestBadShapes(t *testing.T) {
	bad := []func() (*arch.Shape, error){
		func() (*arch.Shape, error) { return arch.Segmental(0, 1) },
		func() (*arch.Shape, error) { return arch.Segmental(10, -1) },
		func() (*arch.Shape, error) { return arch.Segmental(10, 6) },
		func() (*arch.Shape, error) { return arch.Pointed(10, 4) },
		func() (*arch.Shape, error) { return arch.Pointed(-1, 4) },
		func() (*arch.Shape, error) { return arch.Elliptical(10, 0) },
		func() (*arch.Shape, error) { return arch.Parabolic(math.Inf(1), 2) },
		func() (*arch.Shape, error) { return arch.Catenary(10, math.NaN()) },
	}
	for i, f := range bad {
		if _, err := f(); !errors.Is(err, arch.ErrShape) {
			t.Errorf("case %d: %v", i, err)
		}
	}
}
