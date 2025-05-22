package arch_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func TestBasketHandle(t *testing.T) {
	s := testkit.Must(arch.ThreeCentred(10, 3, 60))
	// with 60 degree haunches: r1 = (rise - 0.134 span) / 0.732 and r2 from the half span
	sa, ca := math.Sqrt(3)/2, 0.5
	r1 := (3 - (1-sa)*10/(2*ca)) / (sa - (1-sa)*(1-ca)/ca)
	if !testkit.Within(s.Haunch, r1, 1e-9) || !testkit.Within(s.Radius, (5-r1*(1-ca))/ca, 1e-9) {
		t.Errorf("radii %v %v", s.Haunch, s.Radius)
	}
	if p := s.Point(0.5); !testkit.Within(p.X, 5, 1e-9) || !testkit.Within(p.Y, 3, 1e-9) {
		t.Errorf("crown %v", p)
	}
	if p := s.Point(1); !testkit.Within(p.X, 10, 1e-9) || !testkit.Within(p.Y, 0, 1e-9) {
		t.Errorf("right springing %v", p)
	}
	// the haunch is a circle round (r1, 0) and the curve has no corner where arcs meet
	if d := geom.Dist(s.Point(0.05), geom.P(r1, 0)); !testkit.Within(d, r1, 1e-9) {
		t.Errorf("haunch point %v from its centre", d)
	}
	for _, u := range []float64{0.2, 0.3, 0.7} {
		a, b := s.Tangent(u-0.001), s.Tangent(u+0.001)
		if a.Dot(b) < 0.999 {
			t.Errorf("a corner near t=%v", u)
		}
	}
	if s.Kind != "three-centred" || s.Pointed {
		t.Errorf("%+v", s.Kind)
	}
}

func TestBasketHandlesThatCannotBe(t *testing.T) {
	for _, c := range [][3]float64{{10, 1, 60}, {10, 5, 60}, {10, 3, 0}, {10, 3, 95}, {0, 3, 60}} {
		if _, err := arch.ThreeCentred(c[0], c[1], c[2]); !errors.Is(err, arch.ErrShape) {
			t.Errorf("%v: %v", c, err)
		}
	}
}
