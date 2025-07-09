package mechanism_test

import (
	"errors"
	"math"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/mechanism"
	"github.com/craftbyte-dev/springline/thrust"
)

type setup struct {
	b      loads.Bridge
	ring   thrust.Ring
	dead   []loads.Load
	liveAt func(x float64) ([]loads.Load, error)
}

func bridge(t *testing.T, thickness float64) setup {
	t.Helper()
	s, _ := arch.Segmental(8, 2)
	r, err := arch.NewRing(s, thickness, 1, 22)
	if err != nil {
		t.Fatal(err)
	}
	b := loads.Bridge{Ring: r, Voussoirs: 24, FillAtCrown: 0.3, FillWeight: 19, Dispersal: 26.6}
	dead, err := b.Dead()
	if err != nil {
		t.Fatal(err)
	}
	return setup{
		b:    b,
		ring: thrust.FromBridge(r, b.Pieces(), dead),
		dead: dead,
		liveAt: func(x float64) ([]loads.Load, error) {
			return b.Live([]loads.Axle{{X: x, Load: 100}}, 1)
		},
	}
}

func TestFourHingesUnderAQuarterSpanLoad(t *testing.T) {
	s := bridge(t, 0.3)
	live, _ := s.liveAt(2)
	m, err := mechanism.Collapse(s.ring.Joints, s.dead, live)
	if err != nil {
		t.Fatal(err)
	}
	if !(m.Factor > 0) || math.IsInf(m.Factor, 0) {
		t.Fatalf("factor %v", m.Factor)
	}
	// the hinges alternate between soffit and back
	for k := 1; k < 4; k++ {
		if m.Hinges[k].Outer == m.Hinges[k-1].Outer {
			t.Errorf("hinges %d and %d are both on the same face: %+v", k-1, k, m.Hinges)
		}
	}
	// under the load the ring sags: the soffit cracks open and the hinge forms on the back
	under := false
	for _, h := range m.Hinges {
		if h.Outer && math.Abs(h.At.X-2) < 1 {
			under = true
		}
	}
	if !under {
		t.Errorf("no hinge on the back near the load: %+v", m.Hinges)
	}
}

func TestTheCollapseLoadIsInEquilibrium(t *testing.T) {
	// at collapse, the thrust line through three of the hinges passes through the fourth:
	// the mechanism and the equilibrium meet
	s := bridge(t, 0.3)
	live, _ := s.liveAt(2)
	m, err := mechanism.Collapse(s.ring.Joints, s.dead, live)
	if err != nil {
		t.Fatal(err)
	}
	r := s.ring
	r.Loads = loads.Add(s.dead, live, m.Factor)
	frac := func(h mechanism.Hinge) float64 {
		if h.Outer {
			return 1
		}
		return 0
	}
	h := m.Hinges
	line, err := r.Between(h[0].Joint, frac(h[0]), h[1].Joint, frac(h[1]), h[3].Joint, frac(h[3]))
	if err != nil {
		t.Fatal(err)
	}
	third := line.Crossings[h[2].Joint-h[0].Joint]
	if math.Abs(third.Fraction-frac(h[2])) > 1e-6 {
		t.Errorf("the line meets the third hinge at %v, not %v", third.Fraction, frac(h[2]))
	}
	// and nowhere strays outside the ring between the hinges
	for _, c := range line.Crossings {
		if c.Fraction < -1e-6 || c.Fraction > 1+1e-6 {
			t.Errorf("joint %d at %v", c.Joint, c.Fraction)
		}
	}
}

func TestThickerRingsCarryMore(t *testing.T) {
	thin, thick := bridge(t, 0.25), bridge(t, 0.45)
	l1, _ := thin.liveAt(2)
	l2, _ := thick.liveAt(2)
	m1, _ := mechanism.Collapse(thin.ring.Joints, thin.dead, l1)
	m2, _ := mechanism.Collapse(thick.ring.Joints, thick.dead, l2)
	if !(m2.Factor > m1.Factor) {
		t.Errorf("0.45 m carries %v, 0.25 m %v", m2.Factor, m1.Factor)
	}
}

func TestScanFindsTheWorstPlace(t *testing.T) {
	s := bridge(t, 0.3)
	positions := []float64{0.5, 1, 1.5, 2, 2.5, 3, 3.5, 4, 4.5, 5, 5.5, 6, 6.5, 7, 7.5}
	worst, at, err := mechanism.Scan(s.ring.Joints, s.dead, positions, s.liveAt)
	if err != nil {
		t.Fatal(err)
	}
	if at < 1 || at > 7 || at == 4 {
		t.Errorf("the worst place for a load on an arch is near a quarter span, not %v", at)
	}
	// a mirror image position is as bad
	mirror, _ := s.liveAt(8 - at)
	m, _ := mechanism.Collapse(s.ring.Joints, s.dead, mirror)
	if math.Abs(m.Factor-worst.Factor) > 1e-6*worst.Factor {
		t.Errorf("load at %v fails at %v, its mirror at %v", at, worst.Factor, m.Factor)
	}
	crown, _ := s.liveAt(4)
	mc, _ := mechanism.Collapse(s.ring.Joints, s.dead, crown)
	if mc.Factor <= worst.Factor {
		t.Errorf("a load at the crown fails at %v, less than %v", mc.Factor, worst.Factor)
	}
}

func TestNoMechanism(t *testing.T) {
	s := bridge(t, 0.3)
	none := make([]loads.Load, len(s.dead))
	if _, err := mechanism.Collapse(s.ring.Joints, s.dead, none); !errors.Is(err, mechanism.ErrMechanism) {
		t.Error("no live load")
	}
	if _, err := mechanism.Collapse(s.ring.Joints[:3], s.dead, s.dead); !errors.Is(err, mechanism.ErrMechanism) {
		t.Error("a ring with too few joints")
	}
	bad := func(float64) ([]loads.Load, error) { return nil, loads.ErrLoad }
	if _, _, err := mechanism.Scan(s.ring.Joints, s.dead, []float64{1}, bad); !errors.Is(err, loads.ErrLoad) {
		t.Error("an error from the live loads")
	}
	empty := func(float64) ([]loads.Load, error) { return none, nil }
	if _, _, err := mechanism.Scan(s.ring.Joints, s.dead, []float64{1}, empty); !errors.Is(err, mechanism.ErrMechanism) {
		t.Error("no position fails the ring")
	}
}

func TestScanInParallelGivesTheSameAnswer(t *testing.T) {
	s := bridge(t, 0.3)
	positions := []float64{0.5, 1.5, 2, 2.5, 3.5, 4.5, 5.5, 6, 6.5, 7.5}
	worst, at, err := mechanism.Scan(s.ring.Joints, s.dead, positions, s.liveAt)
	if err != nil {
		t.Fatal(err)
	}
	// try them one by one, a load and its mirror image failing a symmetrical ring at
	// the same factor to within rounding, so the first of them wins
	best, where := math.Inf(1), math.NaN()
	for _, x := range positions {
		live, _ := s.liveAt(x)
		if m, err := mechanism.Collapse(s.ring.Joints, s.dead, live); err == nil && m.Factor < best*(1-1e-7) {
			best, where = m.Factor, x
		}
	}
	if worst.Factor != best || at != where || at > 4 {
		t.Errorf("in parallel %v at %v, in turn %v at %v", worst.Factor, at, best, where)
	}
}

func TestEachPositionInOrder(t *testing.T) {
	s := bridge(t, 0.3)
	positions := []float64{7, 1, 4, 2}
	ps, err := mechanism.Each(s.ring.Joints, s.dead, positions, s.liveAt)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range ps {
		live, _ := s.liveAt(positions[i])
		m, _ := mechanism.Collapse(s.ring.Joints, s.dead, live)
		if p.X != positions[i] || !p.OK || p.Mechanism.Factor != m.Factor {
			t.Errorf("position %d: %+v, alone %v", i, p, m.Factor)
		}
	}
	least, ok := mechanism.Least(ps)
	if !ok || (least.X != 1 && least.X != 2 && least.X != 7) {
		t.Errorf("least at %v", least.X)
	}
	if _, ok := mechanism.Least([]mechanism.Position{{X: 1}}); ok {
		t.Error("a position where nothing fails")
	}
}

func TestAMirrorImageTiesWithTheFirst(t *testing.T) {
	s := bridge(t, 0.3)
	// the same two places in either order give the one listed first
	for _, positions := range [][]float64{{2, 6}, {6, 2}} {
		_, at, err := mechanism.Scan(s.ring.Joints, s.dead, positions, s.liveAt)
		if err != nil || at != positions[0] {
			t.Errorf("%v: at %v, %v", positions, at, err)
		}
	}
}

func TestKinematicsWorkedOutOnce(t *testing.T) {
	s := bridge(t, 0.3)
	k, err := mechanism.Prepare(s.ring.Joints)
	if err != nil {
		t.Fatal(err)
	}
	// the same ways of folding answer for every load put on the ring
	for _, x := range []float64{0.5, 2, 3.3, 4, 6.1} {
		live, _ := s.liveAt(x)
		once, err1 := k.Collapse(s.dead, live)
		fresh, err2 := mechanism.Collapse(s.ring.Joints, s.dead, live)
		if err1 != nil || err2 != nil || once.Factor != fresh.Factor || once.Hinges != fresh.Hinges || once.Rotations != fresh.Rotations {
			t.Errorf("load at %v: %+v %v against %+v %v", x, once, err1, fresh, err2)
		}
	}
	if _, err := mechanism.Prepare(s.ring.Joints[:3]); !errors.Is(err, mechanism.ErrMechanism) {
		t.Error("a ring of three joints")
	}
	if _, err := k.Collapse(s.dead[1:], s.dead); !errors.Is(err, mechanism.ErrMechanism) {
		t.Error("loads that do not match the joints")
	}
	none := make([]loads.Load, len(s.dead))
	if _, err := k.Collapse(s.dead, none); !errors.Is(err, mechanism.ErrMechanism) {
		t.Error("no live load")
	}
}
