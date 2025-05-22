package thrust_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/geom"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/tests/testkit"
	"github.com/craftbyte-dev/springline/thrust"
)

// parabolicRing is a ring of upright joints a metre deep along a parabola, loaded evenly
// along the span: the textbook case whose thrust line is the parabola itself.
func parabolicRing(span, rise, w float64, n int) thrust.Ring {
	y := func(x float64) float64 { return 4 * rise * x * (span - x) / (span * span) }
	var r thrust.Ring
	for i := 0; i <= n; i++ {
		x := span * float64(i) / float64(n)
		r.Joints = append(r.Joints, thrust.Joint{Inner: geom.P(x, y(x)-0.5), Outer: geom.P(x, y(x)+0.5)})
		if i < n {
			xm := span * (float64(i) + 0.5) / float64(n)
			r.Loads = append(r.Loads, loads.Load{X: xm, V: w * span / float64(n)})
		}
	}
	r.Crown = thrust.Joint{Inner: geom.P(span/2, rise-0.5), Outer: geom.P(span/2, rise+0.5)}
	return r
}

func TestParabolaUnderAnEvenLoad(t *testing.T) {
	r := parabolicRing(20, 4, 30, 40)
	l, err := r.Through(0.5, 0.5, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if want := 30.0 * 20 * 20 / (8 * 4); !testkit.Within(l.H, want, 0.005*want) {
		t.Errorf("H = %v, wL2/8f = %v", l.H, want)
	}
	if !testkit.Within(l.Left, 300, 1e-6) || !testkit.Within(l.Right, 300, 1e-6) {
		t.Errorf("reactions %v %v", l.Left, l.Right)
	}
	if !l.Inside() || l.Deviation() > 0.01 {
		t.Errorf("the line strays %v from the middle", l.Deviation())
	}
	// at the springing the force is the resultant of the thrust and the reaction
	c := l.Crossings[0]
	if !testkit.Within(c.Force, math.Hypot(l.H, l.Left), 1e-6) {
		t.Errorf("springing force %v", c.Force)
	}
	// on an upright joint the normal part is the horizontal thrust
	if !testkit.Within(c.Normal, l.H, 1e-6) || !testkit.Within(c.Shear, l.Left, 1e-6) {
		t.Errorf("normal %v shear %v", c.Normal, c.Shear)
	}
}

func TestLiftingTheCrownPointLowersTheThrust(t *testing.T) {
	r := parabolicRing(20, 4, 30, 40)
	low, _ := r.Through(0.5, 0.2, 0.5)
	high, _ := r.Through(0.5, 0.9, 0.5)
	if !(high.H < low.H) {
		t.Errorf("a higher crown point is a flatter thrust: %v against %v", high.H, low.H)
	}
	// a line low at the crown and high at the springings leaves the ring
	// any line of this family through points inside the end and crown joints stays
	// inside; through points outside them, it does not
	if in, _ := r.Through(1, 0, 1); !in.Inside() {
		t.Errorf("deviation %v", in.Deviation())
	}
	if out, _ := r.Through(1.5, -0.4, 1.5); out.Inside() {
		t.Errorf("deviation %v", out.Deviation())
	}
}

func TestThroughARealRing(t *testing.T) {
	s, _ := arch.Segmental(8, 2)
	ring, _ := arch.NewRing(s, 0.45, 6, 22)
	b := loads.Bridge{Ring: ring, Voussoirs: 24, FillAtCrown: 0.5, FillWeight: 19, Dispersal: 26.6}
	dead, err := b.Dead()
	if err != nil {
		t.Fatal(err)
	}
	r := thrust.FromBridge(ring, b.Pieces(), dead)
	if len(r.Joints) != 25 {
		t.Fatalf("%d joints", len(r.Joints))
	}
	l, err := r.Through(0.5, 0.5, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Within(l.Left, l.Right, 1e-6*l.Left) || l.H <= 0 {
		t.Errorf("H %v, reactions %v %v", l.H, l.Left, l.Right)
	}
	// symmetrical crossings
	for i := 0; i < 12; i++ {
		a, z := l.Crossings[i], l.Crossings[24-i]
		if !testkit.Within(a.Fraction, z.Fraction, 1e-6) {
			t.Errorf("joints %d and %d cross at %v and %v", i, 24-i, a.Fraction, z.Fraction)
		}
	}
	if !l.Inside() {
		t.Errorf("a segmental ring under its own fill has a line inside: deviation %v", l.Deviation())
	}
}

func TestThrustLinesThatCannotBe(t *testing.T) {
	if _, err := (thrust.Ring{}).Through(0.5, 0.5, 0.5); !errors.Is(err, thrust.ErrThrust) {
		t.Error("an empty ring")
	}
	// loads that hang below the line between the ends would need tension
	r := parabolicRing(20, 4, 30, 40)
	r.Crown = thrust.Joint{Inner: geom.P(10, -3.5), Outer: geom.P(10, -2.5)}
	if _, err := r.Through(0.5, 0.5, 0.5); !errors.Is(err, thrust.ErrThrust) {
		t.Errorf("a sagging line: %v", err)
	}
	// with no load before the crown, the three points do not fix a line
	flat := thrust.Ring{
		Joints: []thrust.Joint{{Inner: geom.P(0, 0), Outer: geom.P(0, 1)}, {Inner: geom.P(10, 0), Outer: geom.P(10, 1)}},
		Crown:  thrust.Joint{Inner: geom.P(5, 0), Outer: geom.P(5, 1)},
		Loads:  []loads.Load{{X: 5, V: 1}},
	}
	if _, err := flat.Through(0.5, 0.5, 0.5); !errors.Is(err, thrust.ErrThrust) {
		t.Errorf("an unfixed line: %v", err)
	}
	if d := (thrust.Line{Crossings: []thrust.Crossing{{Fraction: math.NaN()}}}).Deviation(); !math.IsInf(d, 1) {
		t.Errorf("a line that misses a joint deviates %v", d)
	}
}

func TestBetweenAgreesWithTheWholeRing(t *testing.T) {
	r := parabolicRing(20, 4, 30, 40)
	whole, err := r.Through(0.5, 0.5, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	// the same line, picked up at joints 0, 20 and 40 by their crossings
	part, err := r.Between(0, 0.5, 20, whole.Crossings[20].Fraction, 40, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Within(part.H, whole.H, 1e-6) || len(part.Crossings) != 41 {
		t.Errorf("H %v against %v", part.H, whole.H)
	}
	// a piece from joint 5 to 35 through the whole line's crossings is the same line
	inner, err := r.Between(5, whole.Crossings[5].Fraction, 18, whole.Crossings[18].Fraction, 35, whole.Crossings[35].Fraction)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Within(inner.H, whole.H, 1e-6) {
		t.Errorf("H over part of the ring %v against %v", inner.H, whole.H)
	}
	for _, c := range inner.Crossings {
		if !testkit.Within(c.Fraction, whole.Crossings[c.Joint].Fraction, 1e-6) {
			t.Errorf("joint %d at %v, the whole line at %v", c.Joint, c.Fraction, whole.Crossings[c.Joint].Fraction)
		}
	}
	if inner.Crossings[0].Joint != 5 || inner.Crossings[30].Joint != 35 {
		t.Error("crossings are numbered by joint")
	}
}

func TestBetweenRefuses(t *testing.T) {
	r := parabolicRing(20, 4, 30, 40)
	for _, js := range [][3]int{{5, 5, 10}, {10, 5, 20}, {0, 10, 41}, {-1, 2, 3}} {
		if _, err := r.Between(js[0], 0.5, js[1], 0.5, js[2], 0.5); !errors.Is(err, thrust.ErrThrust) {
			t.Errorf("%v: %v", js, err)
		}
	}
	if _, err := r.Between(0, 0.5, 20, -30, 40, 0.5); !errors.Is(err, thrust.ErrThrust) {
		t.Error("a line that would sag below its ends")
	}
}
