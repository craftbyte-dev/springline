package arch_test

import (
	"math"
	"math/rand/v2"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

// randomShapes draws arches of every kind at random spans and rises, from the same seed
// each run, so a failure comes back.
func randomShapes(t *testing.T, n int) []*arch.Shape {
	t.Helper()
	rng := rand.New(rand.NewPCG(23, 519))
	var out []*arch.Shape
	for len(out) < n {
		span := 2 + rng.Float64()*28
		rise := span * (0.1 + rng.Float64()*0.4)
		var s *arch.Shape
		var err error
		switch len(out) % 7 {
		case 0:
			s, err = arch.Segmental(span, rise)
		case 1:
			s, err = arch.Semicircular(span)
		case 2:
			s, err = arch.Pointed(span, span*(0.6+rng.Float64()*0.6))
		case 3:
			s, err = arch.Elliptical(span, rise)
		case 4:
			s, err = arch.Parabolic(span, rise)
		case 5:
			s, err = arch.Catenary(span, rise)
		case 6:
			s, err = arch.ThreeCentred(span, rise, 30+rng.Float64()*40)
		}
		if err != nil {
			// a three centred arch cannot be drawn to every rise; draw another
			continue
		}
		out = append(out, s)
	}
	return out
}

func TestEveryShapeSpringsAndCrowns(t *testing.T) {
	for _, s := range randomShapes(t, 140) {
		a, b, c := s.Point(0), s.Point(1), s.Point(0.5)
		if geom.Dist(a, geom.P(0, 0)) > 1e-9 || geom.Dist(b, geom.P(s.Span, 0)) > 1e-9 {
			t.Errorf("%s %.2f: springs at %v and %v", s.Kind, s.Span, a, b)
		}
		if !testkit.Within(c.X, s.Span/2, 1e-9) || !testkit.Within(c.Y, s.Rise, 1e-9) {
			t.Errorf("%s %.2f: crown at %v, rise %v", s.Kind, s.Span, c, s.Rise)
		}
		for _, u := range []float64{0.07, 0.21, 0.33, 0.46} {
			p, q := s.Point(u), s.Point(1-u)
			if !testkit.Within(p.X, s.Span-q.X, 1e-9) || !testkit.Within(p.Y, q.Y, 1e-9) {
				t.Errorf("%s %.2f: not symmetrical at %v", s.Kind, s.Span, u)
			}
			if p.Y <= 0 || p.Y > s.Rise+1e-9 {
				t.Errorf("%s %.2f: height %v at %v outside the rise", s.Kind, s.Span, p.Y, u)
			}
		}
	}
}

func TestHeightsAndLengthsAgreeWithPoints(t *testing.T) {
	for _, s := range randomShapes(t, 70) {
		prev := -1.0
		for i := 1; i < 20; i++ {
			u := float64(i) / 20
			p := s.Point(u)
			h, ok := s.HeightAt(p.X)
			if !ok || !testkit.Within(h, p.Y, 1e-6) {
				t.Errorf("%s %.2f: height %v at x %v, the point is %v", s.Kind, s.Span, h, p.X, p)
			}
			back := s.AtLength(s.Length() * u)
			if back <= prev {
				t.Errorf("%s %.2f: t does not grow along the intrados at %v", s.Kind, s.Span, u)
			}
			prev = back
		}
		if s.Length() <= s.Span || s.Length() >= s.Span+2*s.Rise+1e-9 {
			t.Errorf("%s %.2f: intrados %v long, outside the span and the two sides", s.Kind, s.Span, s.Length())
		}
	}
}

func TestNormalsPointIntoTheRing(t *testing.T) {
	for _, s := range randomShapes(t, 70) {
		for _, u := range []float64{0.1, 0.3, 0.5, 0.7, 0.9} {
			tan, n := s.Tangent(u), s.Normal(u)
			if !testkit.Within(tan.Len(), 1, 1e-9) || !testkit.Within(tan.Dot(n), 0, 1e-9) {
				t.Errorf("%s at %v: tangent %v normal %v", s.Kind, u, tan, n)
			}
			// the extrados sits above the intrados nearer the crown than the springing
			if n.Y <= 0 {
				t.Errorf("%s at %v: normal %v points down", s.Kind, u, n)
			}
		}
		if n := s.Normal(0.5); !testkit.Within(n.X, 0, 1e-6) {
			t.Errorf("%s: crown joint leans %v", s.Kind, n)
		}
	}
}

func TestRingsWeighWhatTheirVoussoirsWeigh(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 11))
	for _, s := range randomShapes(t, 35) {
		d := s.Span * (0.04 + rng.Float64()*0.06)
		r, err := arch.NewRing(s, d, 1+rng.Float64()*6, 18+rng.Float64()*6)
		if err != nil {
			t.Fatalf("%s: %v", s.Kind, err)
		}
		n := 5 + rng.IntN(30)
		sum := 0.0
		for _, v := range r.Voussoirs(n) {
			sum += v.Weight
		}
		if !testkit.Within(sum, r.Weight(), 0.01*r.Weight()) {
			t.Errorf("%s %.2f: %d voussoirs weigh %v, the ring %v", s.Kind, s.Span, n, sum, r.Weight())
		}
		// the ring is about its thickness times the intrados long, a little more outside
		thin := d * s.Length()
		if r.Area() < thin*0.98 || r.Area() > thin*(1+math.Pi*d/s.Length())+1e-9 {
			t.Errorf("%s %.2f: ring area %v for a strip of %v", s.Kind, s.Span, r.Area(), thin)
		}
	}
}
