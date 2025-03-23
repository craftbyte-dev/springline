package templates_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/templates"
)

func near(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

func TestTemplatesOfASemicircle(t *testing.T) {
	s, _ := arch.Semicircular(10)
	r, _ := arch.NewRing(s, 0.6, 1, 22)
	ts := templates.For(r, r.Voussoirs(15))
	// every voussoir of a circular ring is the same wedge: 12 degrees of a 5 m radius
	for _, tp := range ts {
		if !near(tp.Soffit, 2*5*math.Sin(math.Pi/30), 1e-6) || !near(tp.Back, 2*5.6*math.Sin(math.Pi/30), 1e-6) {
			t.Errorf("voussoir %d chords %v and %v", tp.Index, tp.Soffit, tp.Back)
		}
		if !near(tp.Lower, 0.6, 1e-6) || !near(tp.Upper, 0.6, 1e-6) {
			t.Errorf("voussoir %d beds %v and %v", tp.Index, tp.Lower, tp.Upper)
		}
		// radial beds meet the soffit chord at 90 + 6 degrees
		if !near(tp.LowerAngle, 96, 1e-3) || !near(tp.UpperAngle, 96, 1e-3) {
			t.Errorf("voussoir %d bevels %v and %v", tp.Index, tp.LowerAngle, tp.UpperAngle)
		}
		if !near(tp.Sweep, 5*(1-math.Cos(math.Pi/30)), 1e-6) {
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
	if near(ts[0].Back, ts[5].Back, 1e-3) {
		t.Error("an elliptical ring has voussoirs of different shapes")
	}
	if templates.Distinct(ts) != 6 {
		t.Errorf("%d templates", templates.Distinct(ts))
	}
	for _, tp := range ts {
		if tp.BlockLength < tp.Soffit-1e-9 || tp.BlockHeight < 0.5-1e-9 {
			t.Errorf("block %v by %v for voussoir %d", tp.BlockLength, tp.BlockHeight, tp.Index)
		}
		if v := templates.Stone(tp, 0.6); !near(v, tp.BlockLength*tp.BlockHeight*0.6, 1e-12) {
			t.Errorf("stone %v", v)
		}
	}
}
