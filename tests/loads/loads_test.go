package loads_test

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/craftbyte-dev/springline/arch"
	"github.com/craftbyte-dev/springline/loads"
	"github.com/craftbyte-dev/springline/tests/testkit"
)

func bridge(t *testing.T) loads.Bridge {
	t.Helper()
	s, err := arch.Segmental(8, 2)
	if err != nil {
		t.Fatal(err)
	}
	r, err := arch.NewRing(s, 0.45, 6, 22)
	if err != nil {
		t.Fatal(err)
	}
	return loads.Bridge{Ring: r, Voussoirs: 20, FillAtCrown: 0.5, FillWeight: 19, Surfacing: 0.1, SurfacingWeight: 23, Dispersal: 26.6}
}

func TestDeadLoads(t *testing.T) {
	b := bridge(t)
	if !testkit.Within(b.RoadLevel(), 2+0.45+0.5, 1e-12) {
		t.Errorf("road level %v", b.RoadLevel())
	}
	dead, err := b.Dead()
	if err != nil || len(dead) != 20 {
		t.Fatalf("%v %v", len(dead), err)
	}
	// the ring alone weighs its area times 22 per metre width
	ringWeight := b.Ring.Area() * 22
	total := loads.Total(dead)
	if total <= ringWeight {
		t.Errorf("dead load %v does not include the fill over a ring of %v", total, ringWeight)
	}
	// symmetrical about the crown, heaviest at the haunches where the fill is deepest
	for i := 0; i < 10; i++ {
		j := 19 - i
		if !testkit.Within(dead[i].V, dead[j].V, 1e-6) || !testkit.Within(dead[i].X, 8-dead[j].X, 1e-6) {
			t.Errorf("voussoirs %d and %d: %+v %+v", i, j, dead[i], dead[j])
		}
	}
	if dead[0].V <= dead[9].V {
		t.Errorf("springing %v should carry more than the crown %v", dead[0].V, dead[9].V)
	}
}

func TestFillWeightSums(t *testing.T) {
	// with no ring weight and a flat road, the fill over the whole span is the area
	// between the road and the extrados, which a fine sum over x reproduces
	b := bridge(t)
	b.Ring.UnitWeight = 1e-12
	b.Surfacing = 0
	dead, _ := b.Dead()
	road := b.RoadLevel()
	s, r := b.Ring.Shape, b.Ring
	// the extrados runs past the span at the springings by the ring's thickness
	left := s.Extrados(0, r.Thickness).X
	area := 0.0
	const n = 20000
	for i := 0; i < n; i++ {
		p0, p1 := s.Extrados(float64(i)/n, r.Thickness), s.Extrados(float64(i+1)/n, r.Thickness)
		area += (road - (p0.Y+p1.Y)/2) * (p1.X - p0.X)
	}
	if !testkit.Within(loads.Total(dead), area*19, 0.01*area*19) || left >= 0 {
		t.Errorf("fill %v, want %v", loads.Total(dead), area*19)
	}
}

func TestLiveLoads(t *testing.T) {
	b := bridge(t)
	live, err := b.Live([]loads.Axle{{X: 4, Load: 100}}, 2.5)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Within(loads.Total(live), 40, 1e-9) {
		t.Errorf("an axle of 100 kN on 2.5 m carries 40 kN a metre, got %v", loads.Total(live))
	}
	// the load lands round the crown, only on voussoirs within its spread
	carried := 0
	for _, l := range live {
		if l.V > 0 {
			carried++
			if math.Abs(l.X-4) > 1.5 {
				t.Errorf("load at %v, far from the axle", l.X)
			}
		}
	}
	if carried < 2 || carried > 6 {
		t.Errorf("%d voussoirs carry the axle", carried)
	}
	// near the springing the fill is deep, so the load spreads wider
	haunch, _ := b.Live([]loads.Axle{{X: 1, Load: 100}}, 2.5)
	spreadOf := func(ls []loads.Load) int {
		n := 0
		for _, l := range ls {
			if l.V > 0 {
				n++
			}
		}
		return n
	}
	if spreadOf(haunch) <= carried {
		t.Errorf("the haunch spreads over %d, the crown %d", spreadOf(haunch), carried)
	}
}

func TestAddingLoads(t *testing.T) {
	a := []loads.Load{{X: 1, V: 10}, {X: 2, V: 0}}
	b := []loads.Load{{X: 3, V: 10}, {X: 5, V: 4}}
	sum := loads.Add(a, b, 1.5)
	if !testkit.Within(sum[0].V, 25, 1e-12) || !testkit.Within(sum[0].X, (10+45)/25.0, 1e-12) || !testkit.Within(sum[1].X, 5, 1e-12) {
		t.Errorf("%+v", sum)
	}
	if z := loads.Add([]loads.Load{{X: 1, V: 0}}, []loads.Load{{X: 2, V: 0}}, 1); z[0].X != 1 {
		t.Errorf("adding nothing moves the line to %v", z[0].X)
	}
}

func TestBadLoadCases(t *testing.T) {
	b := bridge(t)
	cases := []func(*loads.Bridge){
		func(b *loads.Bridge) { b.Voussoirs = 2 },
		func(b *loads.Bridge) { b.FillAtCrown = -1 },
		func(b *loads.Bridge) { b.Surfacing = 1 },
		func(b *loads.Bridge) { b.FillWeight = -3 },
		func(b *loads.Bridge) { b.Dispersal = 85 },
	}
	for i, c := range cases {
		bad := b
		c(&bad)
		if _, err := bad.Dead(); !errors.Is(err, loads.ErrLoad) {
			t.Errorf("case %d: %v", i, err)
		}
		if _, err := bad.Live(nil, 1); !errors.Is(err, loads.ErrLoad) {
			t.Errorf("case %d live: %v", i, err)
		}
	}
	if _, err := b.Live([]loads.Axle{{X: 9, Load: 1}}, 1); !errors.Is(err, loads.ErrLoad) {
		t.Error("an axle off the span")
	}
	if _, err := b.Live(nil, 0); !errors.Is(err, loads.ErrLoad) {
		t.Error("no effective width")
	}
}

func TestSeparatedRings(t *testing.T) {
	b := bridge(t)
	inner, err := b.Separated(3)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Within(inner.Ring.Thickness, 0.15, 1e-12) || !testkit.Within(inner.Share, 1.0/3, 1e-12) || !testkit.Within(inner.FillAtCrown, 0.8, 1e-12) {
		t.Errorf("%+v", inner)
	}
	// the road stays where it was
	if !testkit.Within(inner.RoadLevel(), b.RoadLevel(), 1e-12) {
		t.Errorf("road at %v, was %v", inner.RoadLevel(), b.RoadLevel())
	}
	// a third of the axle on the inner ring
	whole, _ := b.Live([]loads.Axle{{X: 4, Load: 90}}, 1)
	part, _ := inner.Live([]loads.Axle{{X: 4, Load: 90}}, 1)
	if !testkit.Within(loads.Total(part), loads.Total(whole)/3, 1e-9) {
		t.Errorf("%v against %v", loads.Total(part), loads.Total(whole))
	}
	if _, err := b.Separated(0); !errors.Is(err, loads.ErrLoad) {
		t.Error("no rings")
	}
	b.Share = 2
	if _, err := b.Dead(); !errors.Is(err, loads.ErrLoad) {
		t.Error("a share above one")
	}
}

func TestHaunchBacking(t *testing.T) {
	b := bridge(t)
	plain, _ := b.Dead()
	b.Backing, b.BackingWeight = 1.2, 22
	backed, err := b.Dead()
	if err != nil {
		t.Fatal(err)
	}
	// the haunches are heavier, the crown no different
	if !(backed[0].V > plain[0].V) {
		t.Errorf("springing %v against %v", backed[0].V, plain[0].V)
	}
	if !testkit.Within(backed[10].V, plain[10].V, 1e-9) {
		t.Errorf("crown %v against %v", backed[10].V, plain[10].V)
	}
	// backing as heavy as the fill changes nothing
	b.BackingWeight = b.FillWeight
	same, _ := b.Dead()
	if !testkit.Within(loads.Total(same), loads.Total(plain), 1e-9) {
		t.Errorf("%v against %v", loads.Total(same), loads.Total(plain))
	}
	b.BackingWeight = 0
	if _, err := b.Dead(); !errors.Is(err, loads.ErrLoad) {
		t.Error("backing of no weight")
	}
}

func TestSpreadThroughTwoLayers(t *testing.T) {
	b := bridge(t)
	tan := func(d float64) float64 { return math.Tan(d * math.Pi / 180) }
	if got := b.Spread(0.5); !testkit.Within(got, 0.5*tan(26.6), 1e-12) {
		t.Errorf("one angle: %v", got)
	}
	b.SurfacingDispersal = 45
	if got := b.Spread(0.5); !testkit.Within(got, 0.1+0.4*tan(26.6), 1e-12) {
		t.Errorf("two layers: %v", got)
	}
	if got := b.Spread(0.05); !testkit.Within(got, 0.05, 1e-12) {
		t.Errorf("within the road: %v", got)
	}
	if b.Spread(-1) != 0 {
		t.Error("no depth")
	}
	// a wider spread puts the same load over more of the ring
	narrow, _ := bridge(t).Live([]loads.Axle{{X: 4, Load: 100}}, 1)
	wide, _ := b.Live([]loads.Axle{{X: 4, Load: 100}}, 1)
	if !testkit.Within(loads.Total(narrow), loads.Total(wide), 1e-9) {
		t.Error("the load is the same")
	}
	b.SurfacingDispersal = 85
	if _, err := b.Dead(); !errors.Is(err, loads.ErrLoad) {
		t.Error("too steep a spread")
	}
}

func TestWarningsAboutTheFill(t *testing.T) {
	if w := bridge(t).Warnings(); len(w) != 0 {
		t.Errorf("half a metre of fill on a 2 m rise: %v", w)
	}
	cases := []struct {
		change func(*loads.Bridge)
		want   []string
	}{
		{func(b *loads.Bridge) { b.FillAtCrown, b.Surfacing = 0, 0 }, []string{"no fill over the crown"}},
		{func(b *loads.Bridge) { b.FillAtCrown = 0.2 }, []string{"only 200 mm of fill over the crown, under 300 mm"}},
		{func(b *loads.Bridge) { b.FillAtCrown, b.Surfacing = 0.15, 0.15 }, []string{"only 150 mm", "the surfacing is the whole depth"}},
		{func(b *loads.Bridge) { b.FillAtCrown = 2.5 }, []string{"2.50 m of fill over the crown is more than the 2.00 m"}},
		{func(b *loads.Bridge) { b.Backing, b.BackingWeight = 2.6, 21 }, []string{"rises over the back of the crown at 2.45 m"}},
		{func(b *loads.Bridge) { b.Backing, b.BackingWeight = 3.2, 21 }, []string{"stands above the road at 2.95 m"}},
	}
	for i, c := range cases {
		b := bridge(t)
		c.change(&b)
		got := b.Warnings()
		if len(got) != len(c.want) {
			t.Errorf("case %d: %v", i, got)
			continue
		}
		for j, w := range c.want {
			if !strings.Contains(got[j], w) {
				t.Errorf("case %d: %q does not say %q", i, got[j], w)
			}
		}
	}
}

func TestScalingLoads(t *testing.T) {
	ls := []loads.Load{{X: 1, V: 10}, {X: 3, V: 0}, {X: 5, V: 4}}
	got := loads.Scale(ls, 1.5)
	if len(got) != 3 || got[0] != (loads.Load{X: 1, V: 15}) || got[1] != (loads.Load{X: 3, V: 0}) || got[2] != (loads.Load{X: 5, V: 6}) {
		t.Errorf("%v", got)
	}
	if ls[0].V != 10 {
		t.Error("scaling changed the loads it was given")
	}
}

func TestASaddleOverTheRing(t *testing.T) {
	b := bridge(t)
	s, err := b.Saddle(0.2, 24)
	if err != nil {
		t.Fatal(err)
	}
	if !testkit.Within(s.Ring.Thickness, 0.65, 1e-12) || !testkit.Within(s.FillAtCrown, 0.3, 1e-12) {
		t.Errorf("ring %v, fill %v", s.Ring.Thickness, s.FillAtCrown)
	}
	// 450 mm at 22 and 200 mm at 24
	if want := (0.45*22 + 0.2*24) / 0.65; !testkit.Within(s.Ring.UnitWeight, want, 1e-12) {
		t.Errorf("unit weight %v, want %v", s.Ring.UnitWeight, want)
	}
	if !testkit.Within(s.RoadLevel(), b.RoadLevel(), 1e-12) || b.Ring.Thickness != 0.45 {
		t.Error("the road moved, or the bridge given was changed")
	}
	if _, err := b.Saddle(0.4, 24); err != nil {
		t.Errorf("a saddle up to the surfacing: %v", err)
	}
	for _, c := range [][2]float64{{0.45, 24}, {0, 24}, {0.1, 0}, {math.Inf(1), 24}} {
		if _, err := b.Saddle(c[0], c[1]); !errors.Is(err, loads.ErrLoad) {
			t.Errorf("%v: %v", c, err)
		}
	}
}
