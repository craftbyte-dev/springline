package templates_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/templates"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func TestTemplatesOfASemicircle(t *testing.T) {
	s, _ := arch.Semicircular(10)
	r, _ := arch.NewRing(s, 0.6, 1, 22)
	ts := templates.For(r, r.Voussoirs(15))
	// every voussoir of a circular ring is the same wedge: 12 degrees of a 5 m radius
	for _, tp := range ts {
		if !testkit.Within(tp.Soffit, 2*5*math.Sin(math.Pi/30), 1e-6) || !testkit.Within(tp.Back, 2*5.6*math.Sin(math.Pi/30), 1e-6) {
			t.Errorf("voussoir %d chords %v and %v", tp.Index, tp.Soffit, tp.Back)
		}
		if !testkit.Within(tp.Lower, 0.6, 1e-6) || !testkit.Within(tp.Upper, 0.6, 1e-6) {
			t.Errorf("voussoir %d beds %v and %v", tp.Index, tp.Lower, tp.Upper)
		}
		// radial beds meet the soffit chord at 90 + 6 degrees
		if !testkit.Within(tp.LowerAngle, 96, 1e-3) || !testkit.Within(tp.UpperAngle, 96, 1e-3) {
			t.Errorf("voussoir %d bevels %v and %v", tp.Index, tp.LowerAngle, tp.UpperAngle)
		}
		if !testkit.Within(tp.Sweep, 5*(1-math.Cos(math.Pi/30)), 1e-6) {
			t.Errorf("sweep %v", tp.Sweep)
		}
	}
	if ts[0].Pair != 14 || ts[7].Pair != 7 || templates.Distinct(ts) != 8 {
		t.Errorf("pairs %d and %d, %d templates", ts[0].Pair, ts[7].Pair, templates.Distinct(ts))
	}
}

func TestTemplatesOfAnEllipse(t *testing.T) {
	s, _ := arch.Elliptical(10, 3)
	r, _ := arch.NewRing(s, 0.5, 1, 22)
	ts := templates.For(r, r.Voussoirs(12))
	// the voussoirs of an ellipse differ from springing to crown but pair across it
	if testkit.Within(ts[0].Back, ts[5].Back, 1e-3) {
		t.Error("an elliptical ring has voussoirs of different shapes")
	}
	if templates.Distinct(ts) != 6 {
		t.Errorf("%d templates", templates.Distinct(ts))
	}
	for _, tp := range ts {
		if tp.BlockLength < tp.Soffit-1e-9 || tp.BlockHeight < 0.5-1e-9 {
			t.Errorf("block %v by %v for voussoir %d", tp.BlockLength, tp.BlockHeight, tp.Index)
		}
		if v := templates.Stone(tp, 0.6); !testkit.Within(v, tp.BlockLength*tp.BlockHeight*0.6, 1e-12) {
			t.Errorf("stone %v", v)
		}
	}
}

func TestLiftingTheStones(t *testing.T) {
	s, _ := arch.Semicircular(10)
	r, _ := arch.NewRing(s, 0.6, 3, 22)
	vs := r.Voussoirs(15)
	ts := templates.For(r, vs)
	// a twelfth of the half annulus area, 0.6 m long, at 22 kN/m3
	want := math.Pi / 2 * (5.6*5.6 - 25) / 15 * 0.6 * 22
	if got := templates.Lift(vs[3], 0.6, 22); !testkit.Within(got, want, 1e-3) {
		t.Errorf("lift %v, want %v", got, want)
	}
	if h := templates.Heavy(ts, vs, 0.6, 22, want*1.01); len(h) != 0 {
		t.Errorf("stones lighter than the gear: %v", h)
	}
	// every stone is the same wedge, so all eight templates are too heavy, twins once
	if h := templates.Heavy(ts, vs, 0.6, 22, want*0.99); len(h) != 8 || h[0] > 7 {
		t.Errorf("stones heavier than the gear: %v", h)
	}
}

func TestCoursesAcrossTheBarrel(t *testing.T) {
	cases := []struct {
		width, course, last float64
		n                   int
	}{
		{3, 0.6, 0.6, 5},
		{3.3, 0.6, 0.3, 6},
		{0.4, 0.6, 0.4, 1},
		{0, 0.6, 0, 0},
	}
	for _, c := range cases {
		n, last := templates.Courses(c.width, c.course)
		if n != c.n || !testkit.Within(last, c.last, 1e-9) {
			t.Errorf("%v over %v: %d, last %v", c.width, c.course, n, last)
		}
	}
}
